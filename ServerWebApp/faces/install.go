package faces

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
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

// The SHA-256 of each file installed, so a tampered or truncated download never reaches the app. The models are
// checked once taken out of the pack, which GitHub publishes no digest for; the libraries' archives match the
// digests on ONNX Runtime's release page.
var (
	modelSums = map[string]string{
		detectorModel: "5838f7fe053675b1c7a08b633df49e7af5495cee0493c7dcf6697200b85b5b91",
		embedderModel: "4c06341c33c2ca1f86781dab0e829f88ad5b64be9fba56e56bc9ebdefc619e43",
	}
	onnxRuntimeSums = map[string]string{
		"linux-x64":     "cc5c72baf5ae5c8238a6841f0897227be2d02826b9cf98eaf02fdefaeeb03a57",
		"linux-aarch64": "c5b8b3cca31f3d643a3b313b8f42e2d0f16a4fcefd02cda343d97bd5306afaab",
		"osx-arm64":     "1031b36dd3bdaa8d976a6130d9cf2a05e9be320b93ae804f8427b91dc3432afc",
	}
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
	archive, err := download(ctx, modelsURL, "")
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
		err = save(model, filepath.Join(dir, name), modelSums[name])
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

	archive, err := download(ctx, url, onnxRuntimeSums[platform])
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
			// The archive's digest already vouches for it.
			return save(files, target, "")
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

// download fetches url into a temporary file, rewound and ready to read. With a sum, a file whose SHA-256 differs
// is an error.
func download(ctx context.Context, url, sum string) (*os.File, error) {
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
	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(file, hash), response.Body); err != nil {
		file.Close()
		os.Remove(file.Name())
		return nil, err
	}
	if err := checkSum(url, hash, sum); err != nil {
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
// never leaves half a model behind. With a sum, a file whose SHA-256 differs
// is never put in place.
func save(r io.Reader, target, sum string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(target), ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(file, hash), r); err != nil {
		file.Close()
		return err
	}
	if err := checkSum(filepath.Base(target), hash, sum); err != nil {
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

// checkSum fails unless the hash written so far is sum; an empty sum checks nothing.
func checkSum(name string, written hash.Hash, sum string) error {
	if got := hex.EncodeToString(written.Sum(nil)); sum != "" && got != sum {
		return fmt.Errorf("%s has SHA-256 %s, want %s", name, got, sum)
	}

	return nil
}
