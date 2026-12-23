//go:build cgo

package faces_test

import (
	"os"
	"path/filepath"
	"testing"

	"app/faces"
)

func TestALoadThatFailsHalfwayCanBeTriedAgain(t *testing.T) {
	library := os.Getenv("ONNXRUNTIME_LIB")
	detector, err := os.ReadFile("../storage/app/private/models/det_10g.onnx")
	if library == "" || err != nil {
		t.Skip("set ONNXRUNTIME_LIB and run faces:install to load the models")
	}
	// The detector loads, then the embedder is missing...
	models := t.TempDir()
	if err := os.WriteFile(filepath.Join(models, "det_10g.onnx"), detector, 0o600); err != nil {
		t.Fatal(err)
	}

	for range 3 {
		if _, err := faces.New(library, models); err == nil {
			t.Fatal("loaded without the embedder")
		}
	}
	if _, err := faces.New(library, "../storage/app/private/models"); err != nil {
		t.Fatalf("a full load after failed ones: %v", err)
	}
}
