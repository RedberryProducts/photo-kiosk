// Package faces finds faces in a photo and turns each one into a 512-number
// "fingerprint" (embedding) with two InsightFace ONNX models run by ONNX Runtime:
//
//   - SCRFD (det_10g) finds the faces and five landmarks on each: both eyes,
//     the nose tip and both mouth corners.
//   - ArcFace (w600k_r50) turns an aligned face into an embedding.
//
// Before a face is embedded it is aligned: rotated, scaled and moved so its
// landmarks sit where the recognition model saw them during training. Two
// embeddings of the same person then point in nearly the same direction,
// which cosine similarity measures.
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

const (
	detectSize = 640
	faceSize   = 112
	embedSize  = 512

	minScore   = 0.5
	maxOverlap = 0.4

	// Quality limits, tuned by hand on a few dozen booth photos (see eval_test.go)...
	minClearScore = 0.72 // Clear faces score 0.74+; covered or odd ones lower
	maxOutside    = 0.05
	maxMisfit     = 6.5
	minSharpness  = 40.0
	minStrength   = 18.0
)

var strides = []int{8, 16, 32}

// Where ArcFace expects the eyes, nose and mouth corners in a 112×112 face...
var template = [5][2]float64{
	{38.2946, 51.6963},
	{73.5318, 51.5014},
	{56.0252, 71.7366},
	{41.5493, 92.3655},
	{70.7299, 92.2041},
}

type Point struct {
	X, Y float64
}

type Face struct {
	Box       image.Rectangle
	Landmarks [5]Point
	Score     float32
	Embedding []float32

	// Quality is empty for a clear, frontal face, or says why the face is a
	// poor sample: "small", "cut", "turned", "tilted", "blurry" or "covered"...
	Quality string

	// The measurements Quality is decided from...
	Sharpness float64 // Variance of the Laplacian: low when blurry
	Misfit    float64 // How far the landmarks sit from the template after alignment, in pixels: high when the head is tilted
	Outside   float64 // Share of the aligned face that falls outside the photo
	Strength  float64 // Length of the embedding before normalizing: low for covered or unclear faces
}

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

// Similarity is the cosine similarity of two normalized embeddings: about 1
// for the same face, near 0 for strangers.
func Similarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dot float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
	}

	return dot
}

// ThumbnailSize is the width and height of a guest's thumbnail.
const ThumbnailSize = 200

// Portraits crops the thumbnails of a photo's guests. It brightens the photo
// once, on the first thumbnail, rather than once for every guest.
type Portraits struct {
	photo  image.Image
	bright *image.RGBA
}

// NewPortraits prepares the thumbnails of a photo's guests.
func NewPortraits(photo image.Image) *Portraits {
	return &Portraits{photo: photo}
}

// Thumbnail returns a square portrait of the face with its hair and a bit
// of the neck, which people recognize far better than the tight crop the
// model sees.
func (p *Portraits) Thumbnail(face Face) image.Image {
	if p.bright == nil {
		p.bright, _ = brighten(toRGBA(p.photo))
	}
	thumb := image.NewRGBA(image.Rect(0, 0, ThumbnailSize, ThumbnailSize))
	draw.CatmullRom.Scale(thumb, thumb.Bounds(), p.bright, portrait(p.photo.Bounds(), face.Box), draw.Src, nil)

	return thumb
}

// portrait frames a face box in a square almost twice its size, a little above
// its middle for the hair, moved inside the photo where it would overflow.
func portrait(bounds, box image.Rectangle) image.Rectangle {
	side := min(max(box.Dx(), box.Dy())*9/5, bounds.Dx(), bounds.Dy())
	cx, cy := (box.Min.X+box.Max.X)/2, (box.Min.Y+box.Max.Y)/2-box.Dy()/10
	x := min(max(cx-side/2, bounds.Min.X), bounds.Max.X-side)
	y := min(max(cy-side/2, bounds.Min.Y), bounds.Max.Y-side)

	return image.Rect(x, y, x+side, y+side)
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

func mirror(img *image.RGBA) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.SetRGBA(b.Max.X-1-(x-b.Min.X), y, img.RGBAAt(x, y))
		}
	}

	return out
}

// align maps the face onto a 112×112 picture so its five landmarks land on
// the template, using the rotation + scale + shift that fits them best. It
// also returns how badly the landmarks still miss the template (misfit) and
// what share of the picture had to come from outside the photo.
func align(img *image.RGBA, landmarks [5]Point) (*image.RGBA, float64, float64) {
	var srcMean, dstMean Point
	for i := range 5 {
		srcMean.X += landmarks[i].X / 5
		srcMean.Y += landmarks[i].Y / 5
		dstMean.X += template[i][0] / 5
		dstMean.Y += template[i][1] / 5
	}

	// Least-squares fit of dst = [a -b; b a]·src + t (Umeyama, 2D)...
	var a, b, norm float64
	for i := range 5 {
		px, py := landmarks[i].X-srcMean.X, landmarks[i].Y-srcMean.Y
		qx, qy := template[i][0]-dstMean.X, template[i][1]-dstMean.Y
		a += px*qx + py*qy
		b += px*qy - py*qx
		norm += px*px + py*py
	}
	a, b = a/norm, b/norm
	tx := dstMean.X - (a*srcMean.X - b*srcMean.Y)
	ty := dstMean.Y - (b*srcMean.X + a*srcMean.Y)

	// A rotation and scale can't fix a head tilted up or down, so the
	// landmarks of a tilted face stay far from the template...
	var misfit float64
	for i := range 5 {
		mx := a*landmarks[i].X - b*landmarks[i].Y + tx
		my := b*landmarks[i].X + a*landmarks[i].Y + ty
		misfit += math.Hypot(mx-template[i][0], my-template[i][1]) / 5
	}

	// For every output pixel, walk the transform backwards to find its source pixel...
	det := a*a + b*b
	bounds := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, faceSize, faceSize))
	outside := 0
	for y := range faceSize {
		for x := range faceSize {
			qx, qy := float64(x)-tx, float64(y)-ty
			sx := (a*qx + b*qy) / det
			sy := (-b*qx + a*qy) / det
			if !image.Pt(int(sx), int(sy)).In(bounds) {
				outside++
			}
			sample(img, sx, sy, out.Pix[out.PixOffset(x, y):])
		}
	}

	return out, misfit, float64(outside) / (faceSize * faceSize)
}

// sample reads img at a fractional position with bilinear interpolation.
func sample(img *image.RGBA, x, y float64, dst []uint8) {
	b := img.Bounds()
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)

	pixel := func(px, py, c int) float64 {
		px = min(max(px, b.Min.X), b.Max.X-1)
		py = min(max(py, b.Min.Y), b.Max.Y-1)
		return float64(img.Pix[img.PixOffset(px, py)+c])
	}

	for c := range 3 {
		top := pixel(x0, y0, c)*(1-fx) + pixel(x0+1, y0, c)*fx
		bottom := pixel(x0, y0+1, c)*(1-fx) + pixel(x0+1, y0+1, c)*fx
		dst[c] = uint8(top*(1-fy) + bottom*fy)
	}
	dst[3] = 255
}

// quality explains why a face makes a poor sample, or returns "" for a good one.
func quality(face Face) string {
	left, right, nose := face.Landmarks[0], face.Landmarks[1], face.Landmarks[2]
	eyes := math.Hypot(right.X-left.X, right.Y-left.Y)

	switch {
	case eyes < 30:
		return "small"
	case face.Outside > maxOutside:
		return "cut"
	case turned(left, right, nose):
		return "turned"
	case face.Misfit > maxMisfit:
		return "tilted"
	case face.Sharpness < minSharpness:
		return "blurry"
	case face.Score < minClearScore, face.Strength < minStrength:
		return "covered"
	}

	return ""
}

// turned reports whether the nose sits far from the middle of the eyes,
// which happens when the head is turned to the side...
func turned(left, right, nose Point) bool {
	ex, ey := right.X-left.X, right.Y-left.Y
	along := ((nose.X-left.X)*ex + (nose.Y-left.Y)*ey) / (ex*ex + ey*ey)

	return along < 0.25 || along > 0.75
}

// sharpness is the variance of the Laplacian of the grey face (how much
// neighbouring pixels differ), divided by the variance of the grey face
// itself so a dark or low-contrast face isn't mistaken for a blurry one:
// low for a blurry face, high for a sharp one.
func sharpness(img *image.RGBA) float64 {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	grey := func(x, y int) float64 {
		i := img.PixOffset(x, y)
		return 0.299*float64(img.Pix[i]) + 0.587*float64(img.Pix[i+1]) + 0.114*float64(img.Pix[i+2])
	}

	var lapSum, lapSq, greySum, greySq float64
	n := 0
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			g := grey(x, y)
			v := 4*g - grey(x-1, y) - grey(x+1, y) - grey(x, y-1) - grey(x, y+1)
			lapSum += v
			lapSq += v * v
			greySum += g
			greySq += g * g
			n++
		}
	}

	variance := func(sum, sq float64) float64 {
		mean := sum / float64(n)
		return sq/float64(n) - mean*mean
	}

	contrast := variance(greySum, greySq)
	if contrast < 1 {
		return 0
	}

	return 1000 * variance(lapSum, lapSq) / contrast
}

// Photos darker than this average brightness (0–255) are lifted before
// faces are looked for: in a dim room the detector misses many faces.
const (
	darkBelow    = 80.0
	brightenedTo = 115.0
)

// brighten returns a copy of a dark photo with its shadows lifted by a
// gamma curve, or the photo itself when it is bright enough, and whether
// the photo was dark.
func brighten(img *image.RGBA) (*image.RGBA, bool) {
	if img.Stride != 4*img.Bounds().Dx() {
		packed := image.NewRGBA(img.Bounds())
		draw.Draw(packed, packed.Bounds(), img, img.Bounds().Min, draw.Src)
		img = packed
	}
	var sum float64
	pix := img.Pix
	samples := 0
	for i := 0; i+3 < len(pix); i += 4 * 7 {
		sum += 0.299*float64(pix[i]) + 0.587*float64(pix[i+1]) + 0.114*float64(pix[i+2])
		samples++
	}
	if samples == 0 {
		return img, false
	}
	mean := max(sum/float64(samples), 1)
	if mean >= darkBelow {
		return img, false
	}

	gamma := math.Log(brightenedTo/255) / math.Log(mean/255)
	var curve [256]uint8
	for v := range curve {
		curve[v] = uint8(math.Round(255 * math.Pow(float64(v)/255, gamma)))
	}
	out := image.NewRGBA(img.Bounds())
	for i := 0; i+3 < len(pix); i += 4 {
		out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = curve[pix[i]], curve[pix[i+1]], curve[pix[i+2]], pix[i+3]
	}

	return out, true
}

// smooth averages each pixel with its eight neighbors.
func smooth(img *image.RGBA) *image.RGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	out := image.NewRGBA(img.Bounds())
	for y := range h {
		for x := range w {
			var sum [3]int
			n := 0
			for yy := max(y-1, 0); yy <= min(y+1, h-1); yy++ {
				for xx := max(x-1, 0); xx <= min(x+1, w-1); xx++ {
					i := yy*img.Stride + xx*4
					sum[0] += int(img.Pix[i])
					sum[1] += int(img.Pix[i+1])
					sum[2] += int(img.Pix[i+2])
					n++
				}
			}
			i := y*out.Stride + x*4
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = uint8(sum[0]/n), uint8(sum[1]/n), uint8(sum[2]/n), 255
		}
	}

	return out
}

func toRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}

	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)

	return rgba
}

// fillTensor writes img into data in the NCHW layout the models expect:
// all red values, then all green, then all blue.
func fillTensor(data []float32, img *image.RGBA, scale func(float32) float32) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	plane := w * h
	for y := range h {
		for x := range w {
			i := img.PixOffset(img.Bounds().Min.X+x, img.Bounds().Min.Y+y)
			p := y*w + x
			data[p] = scale(float32(img.Pix[i]))
			data[plane+p] = scale(float32(img.Pix[i+1]))
			data[2*plane+p] = scale(float32(img.Pix[i+2]))
		}
	}
}

func overlap(a, b image.Rectangle) float64 {
	inter := a.Intersect(b)
	if inter.Empty() {
		return 0
	}

	ai := float64(inter.Dx() * inter.Dy())
	union := float64(a.Dx()*a.Dy()+b.Dx()*b.Dy()) - ai

	return ai / union
}

func normalize(v []float32) ([]float32, float64) {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}

	norm := float32(math.Sqrt(sum))
	out := make([]float32, len(v))
	if norm == 0 {
		return out, 0 // Left as it is rather than divided into NaN, which matches nobody and can't be stored
	}
	for i, x := range v {
		out[i] = x / norm
	}

	return out, float64(norm)
}
