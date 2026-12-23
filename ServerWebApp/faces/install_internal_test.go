package faces

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestADownloadWithTheWrongChecksumIsNeverInstalled(t *testing.T) {
	target := filepath.Join(t.TempDir(), "model.onnx")

	err := save(strings.NewReader("not the model"), target, modelSums[detectorModel])

	if err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("got %v, want a checksum error", err)
	}
	if !missing(target) {
		t.Fatal("the file was installed anyway")
	}
	if left, _ := os.ReadDir(filepath.Dir(target)); len(left) > 0 {
		t.Fatalf("%d files left behind", len(left))
	}
}

func TestADownloadWithTheRightChecksumIsInstalled(t *testing.T) {
	target := filepath.Join(t.TempDir(), "model.onnx")
	sum := "9372c470eeadd5ecd9c3c74c2b3cb633f8e2f2fad799250a0f70d652b6b825e4" // the SHA-256 of "model"

	if err := save(strings.NewReader("model"), target, sum); err != nil {
		t.Fatal(err)
	}
	if saved, _ := os.ReadFile(target); string(saved) != "model" {
		t.Fatalf("installed %q", saved)
	}
}
