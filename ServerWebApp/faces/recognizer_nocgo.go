//go:build !cgo

package faces

import (
	"errors"
	"image"
)

// errNoCgo is what recognition answers in a build without cgo, which can't
// load ONNX Runtime. The rest of the app still builds and runs, so a host
// that builds without a C compiler loses the leaderboard, not the gallery.
var errNoCgo = errors.New("faces: this build has no cgo, so it can't load ONNX Runtime; build it with CGO_ENABLED=1")

type Recognizer struct{}

func New(libraryPath, modelsDir string) (*Recognizer, error) {
	return nil, errNoCgo
}

func (*Recognizer) Find(image.Image) ([]Face, error) {
	return nil, errNoCgo
}
