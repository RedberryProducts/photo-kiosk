//go:build cgo

package faces

import (
	"image"
	"math"
	"path/filepath"
	"slices"
	"sort"
	"sync"

	ort "github.com/yalue/onnxruntime_go"
	"golang.org/x/image/draw"
)

// Available says whether this build can recognize faces.
const Available = true

// Recognizer finds faces with the InsightFace models, one photo at a time.
type Recognizer struct {
	mu sync.Mutex

	detector    *ort.AdvancedSession
	detectInput *ort.Tensor[float32]
	scores      []*ort.Tensor[float32]
	boxes       []*ort.Tensor[float32]
	landmarks   []*ort.Tensor[float32]

	embedder  *ort.AdvancedSession
	faceInput *ort.Tensor[float32]
	embedding *ort.Tensor[float32]
}

// destroy frees the sessions, then the tensors they were bound to.
func (r *Recognizer) destroy() {
	for _, session := range []*ort.AdvancedSession{r.detector, r.embedder} {
		if session != nil {
			session.Destroy()
		}
	}
	tensors := append(append(append([]*ort.Tensor[float32]{r.detectInput, r.faceInput, r.embedding}, r.scores...), r.boxes...), r.landmarks...)
	for _, tensor := range tensors {
		if tensor != nil {
			tensor.Destroy()
		}
	}
	*r = Recognizer{}
}

// New loads the ONNX Runtime library and both models. It takes a few
// seconds, so build one Recognizer and share it.
func New(libraryPath, modelsDir string) (_ *Recognizer, err error) {
	ort.SetSharedLibraryPath(libraryPath)
	if !ort.IsInitialized() {
		if err := ort.InitializeEnvironment(); err != nil {
			return nil, err
		}
	}

	r := &Recognizer{}
	// Sessions and tensors live outside Go's heap, so a load that fails halfway
	// frees what it made; the next job tries again from nothing.
	defer func() {
		if err != nil {
			r.destroy()
		}
	}()

	if r.detectInput, err = ort.NewEmptyTensor[float32](ort.NewShape(1, 3, detectSize, detectSize)); err != nil {
		return nil, err
	}

	// SCRFD answers at three scales (strides 8, 16 and 32 pixels), with two
	// anchors per grid cell, so it has nine outputs: scores, boxes and landmarks per stride...
	var outputs []ort.Value
	for _, kind := range []int{1, 4, 10} {
		for _, stride := range strides {
			cells := (detectSize / stride) * (detectSize / stride) * 2
			tensor, tensorErr := ort.NewEmptyTensor[float32](ort.NewShape(int64(cells), int64(kind)))
			if tensorErr != nil {
				return nil, tensorErr
			}
			outputs = append(outputs, tensor)
			switch kind {
			case 1:
				r.scores = append(r.scores, tensor)
			case 4:
				r.boxes = append(r.boxes, tensor)
			case 10:
				r.landmarks = append(r.landmarks, tensor)
			}
		}
	}

	r.detector, err = ort.NewAdvancedSession(filepath.Join(modelsDir, detectorModel),
		[]string{"input.1"}, []string{"448", "471", "494", "451", "474", "497", "454", "477", "500"},
		[]ort.Value{r.detectInput}, outputs, nil)
	if err != nil {
		return nil, err
	}

	if r.faceInput, err = ort.NewEmptyTensor[float32](ort.NewShape(1, 3, faceSize, faceSize)); err != nil {
		return nil, err
	}
	if r.embedding, err = ort.NewEmptyTensor[float32](ort.NewShape(1, embedSize)); err != nil {
		return nil, err
	}
	r.embedder, err = ort.NewAdvancedSession(filepath.Join(modelsDir, embedderModel),
		[]string{"input.1"}, []string{"683"},
		[]ort.Value{r.faceInput}, []ort.Value{r.embedding}, nil)
	if err != nil {
		return nil, err
	}

	return r, nil
}

// Find returns every face in img with its embedding.
func (r *Recognizer) Find(img image.Image) ([]Face, error) {
	// The sessions share their input and output tensors, so one photo at a time...
	r.mu.Lock()
	defer r.mu.Unlock()

	rgba, dark := brighten(toRGBA(img))

	// A dim photo is grainy once brightened, and the grain hides faces from
	// the detector; it looks at a smoothed copy, the embedder at the sharp one.
	seen := rgba
	if dark {
		seen = smooth(rgba)
	}
	found, err := r.detect(seen)
	if err != nil {
		return nil, err
	}

	for i := range found {
		aligned, misfit, outside := align(rgba, found[i].Landmarks)

		found[i].Misfit, found[i].Outside = misfit, outside
		found[i].Sharpness = sharpness(aligned)

		if found[i].Embedding, found[i].Strength, err = r.embed(aligned); err != nil {
			return nil, err
		}

		found[i].Quality = quality(found[i])
	}

	return found, nil
}

func (r *Recognizer) detect(img *image.RGBA) ([]Face, error) {
	// Shrink the photo to fit 640×640 without stretching it; the rest stays black...
	bounds := img.Bounds()
	scale := math.Min(float64(detectSize)/float64(bounds.Dx()), float64(detectSize)/float64(bounds.Dy()))
	canvas := image.NewRGBA(image.Rect(0, 0, detectSize, detectSize))
	fitted := image.Rect(0, 0, int(float64(bounds.Dx())*scale), int(float64(bounds.Dy())*scale))
	draw.BiLinear.Scale(canvas, fitted, img, bounds, draw.Src, nil)

	fillTensor(r.detectInput.GetData(), canvas, func(v float32) float32 { return (v - 127.5) / 128 })

	if err := r.detector.Run(); err != nil {
		return nil, err
	}

	var candidates []Face
	for s, stride := range strides {
		cells := detectSize / stride
		scores, boxes, landmarks := r.scores[s].GetData(), r.boxes[s].GetData(), r.landmarks[s].GetData()

		for i, score := range scores {
			if score < minScore {
				continue
			}

			// Each anchor sits at a grid cell's corner; boxes and landmarks are
			// distances from it in units of the stride...
			cell := i / 2
			cx, cy := float64(cell%cells*stride), float64(cell/cells*stride)
			unscale := func(v float64) float64 { return v / scale }

			b := boxes[i*4 : i*4+4]
			face := Face{
				Score: score,
				Box: image.Rect(
					bounds.Min.X+int(unscale(cx-float64(b[0])*float64(stride))),
					bounds.Min.Y+int(unscale(cy-float64(b[1])*float64(stride))),
					bounds.Min.X+int(unscale(cx+float64(b[2])*float64(stride))),
					bounds.Min.Y+int(unscale(cy+float64(b[3])*float64(stride))),
				).Intersect(bounds),
			}

			k := landmarks[i*10 : i*10+10]
			for p := range 5 {
				face.Landmarks[p] = Point{
					X: float64(bounds.Min.X) + unscale(cx+float64(k[p*2])*float64(stride)),
					Y: float64(bounds.Min.Y) + unscale(cy+float64(k[p*2+1])*float64(stride)),
				}
			}

			if !face.Box.Empty() {
				candidates = append(candidates, face)
			}
		}
	}

	// The model reports each face several times with slightly different boxes;
	// keep the best one and drop the rest that overlap it (non-maximum suppression)...
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].Score > candidates[j].Score })
	var kept []Face
	for _, c := range candidates {
		duplicate := false
		for _, k := range kept {
			if overlap(c.Box, k.Box) > maxOverlap {
				duplicate = true
				break
			}
		}
		if !duplicate {
			kept = append(kept, c)
		}
	}

	return kept, nil
}

// embed returns the normalized embedding and its length before normalizing.
// The face and its mirror image are both fingerprinted and added up: the
// sum depends less on which way the light falls or the head turns, so photos
// of one person come out more alike. Strength is the plain face's.
func (r *Recognizer) embed(aligned *image.RGBA) ([]float32, float64, error) {
	scale := func(v float32) float32 { return (v - 127.5) / 127.5 }

	fillTensor(r.faceInput.GetData(), aligned, scale)
	if err := r.embedder.Run(); err != nil {
		return nil, 0, err
	}
	sum := slices.Clone(r.embedding.GetData())
	_, strength := normalize(sum)

	fillTensor(r.faceInput.GetData(), mirror(aligned), scale)
	if err := r.embedder.Run(); err != nil {
		return nil, 0, err
	}
	for i, v := range r.embedding.GetData() {
		sum[i] += v
	}
	embedding, _ := normalize(sum)

	return embedding, strength, nil
}
