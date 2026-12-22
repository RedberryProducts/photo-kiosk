package faces

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Files says where the face models and the ONNX Runtime library live.
type Files struct {
	Library string // the ONNX Runtime shared library
	Models  string // the folder holding the two models
}

// DefaultFiles keeps everything in private storage, which git ignores: the
// models are too big for the repository, and their license doesn't allow
// passing them on.
var DefaultFiles = Files{
	Library: "storage/app/private/onnxruntime/libonnxruntime" + libraryExtension(),
	Models:  "storage/app/private/models",
}

const (
	detectorModel = "det_10g.onnx"   // SCRFD, finds faces and their landmarks
	embedderModel = "w600k_r50.onnx" // ArcFace, turns a face into a fingerprint

	// InsightFace's buffalo_l pack, licensed for non-commercial research only.
	modelsURL = "https://github.com/deepinsight/insightface/releases/download/v0.7/buffalo_l.zip"

	onnxRuntimeVersion = "1.31.0"
)

// Install downloads whatever of the models and the library is missing.
// say reports progress.
func Install(ctx context.Context, files Files, say func(string)) error {
	if missing(filepath.Join(files.Models, detectorModel)) || missing(filepath.Join(files.Models, embedderModel)) {
		say("Downloading the face models (about 280 MB)...")
		if err := installModels(ctx, files.Models); err != nil {
			return fmt.Errorf("face models: %w", err)
		}
	}

	if missing(files.Library) {
		say("Downloading ONNX Runtime " + onnxRuntimeVersion + "...")
		if err := installLibrary(ctx, files.Library); err != nil {
			return fmt.Errorf("onnx runtime: %w", err)
		}
	}

	return nil
}

func installModels(ctx context.Context, dir string) error {
	archive, err := download(ctx, modelsURL)
	if err != nil {
		return err
	}
	defer os.Remove(archive.Name())
	defer archive.Close()

	info, err := archive.Stat()
	if err != nil {
		return err
	}
	pack, err := zip.NewReader(archive, info.Size())
	if err != nil {
		return err
	}

	wanted := map[string]bool{detectorModel: true, embedderModel: true}
	for _, f := range pack.File {
		name := path.Base(f.Name)
		if !wanted[name] {
			continue
		}
		model, err := f.Open()
		if err != nil {
			return err
		}
		err = save(model, filepath.Join(dir, name))
		model.Close()
		if err != nil {
			return err
		}
		delete(wanted, name)
	}
	if len(wanted) > 0 {
		return fmt.Errorf("%s doesn't hold %v", modelsURL, wanted)
	}

	return nil
}

func installLibrary(ctx context.Context, target string) error {
	platform, err := onnxRuntimePlatform()
	if err != nil {
		return err
	}
	url := fmt.Sprintf("https://github.com/microsoft/onnxruntime/releases/download/v%s/onnxruntime-%s-%s.tgz",
		onnxRuntimeVersion, platform, onnxRuntimeVersion)

	archive, err := download(ctx, url)
	if err != nil {
		return err
	}
	defer os.Remove(archive.Name())
	defer archive.Close()

	unzipped, err := gzip.NewReader(archive)
	if err != nil {
		return err
	}
	defer unzipped.Close()
	files := tar.NewReader(unzipped)
	for {
		header, err := files.Next()
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%s holds no ONNX Runtime library", url)
		}
		if err != nil {
			return err
		}

		// The real file carries the full version, like libonnxruntime.so.1.31.0;
		// the shorter names next to it are links to it.
		name := path.Base(header.Name)
		if header.Typeflag == tar.TypeReg && strings.HasPrefix(name, "libonnxruntime") &&
			strings.Contains(name, onnxRuntimeVersion) && !strings.Contains(name, "providers") {
			return save(files, target)
		}
	}
}

func onnxRuntimePlatform() (string, error) {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "linux/amd64":
		return "linux-x64", nil
	case "linux/arm64":
		return "linux-aarch64", nil
	case "darwin/arm64":
		return "osx-arm64", nil
	}

	return "", fmt.Errorf("no ONNX Runtime download for %s/%s", runtime.GOOS, runtime.GOARCH)
}

func libraryExtension() string {
	if runtime.GOOS == "darwin" {
		return ".dylib"
	}

	return ".so"
}

// downloads gives up on a stalled download rather than hanging a build; the
// limit leaves room for the 300 MB of models on a slow connection.
var downloads = &http.Client{Timeout: 30 * time.Minute}

// download fetches url into a temporary file, rewound and ready to read.
func download(ctx context.Context, url string) (*os.File, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := downloads.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, response.Status)
	}

	file, err := os.CreateTemp("", "faces-download-*")
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(file, response.Body); err != nil {
		file.Close()
		os.Remove(file.Name())
		return nil, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		file.Close()
		os.Remove(file.Name())
		return nil, err
	}

	return file, nil
}

// save writes r to target through a temporary file, so a broken download
// never leaves half a model behind.
func save(r io.Reader, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(target), ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	if _, err := io.Copy(file, r); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	// CreateTemp makes the file readable by its owner alone; the app may run as another user...
	if err := os.Chmod(file.Name(), 0o644); err != nil {
		return err
	}

	return os.Rename(file.Name(), target)
}

func missing(file string) bool {
	_, err := os.Stat(file)

	return err != nil
}
