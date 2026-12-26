package services

import (
	"cmp"
	"context"
	"strings"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/faces"
	"app/roast"
)

type Services struct {
	LocalKioskToken string

	// Faces loads the face models the first time it is called, since they
	// take a second and a few hundred megabytes; it returns the same
	// recognizer after that. A load that fails is tried again on the next
	// call, so a worker that started before the models were there recovers.
	Faces func() (faces.Finder, error)

	// FaceFiles says where the face models and ONNX Runtime live.
	FaceFiles faces.Files

	Roasts *roast.Writer
}

func New(env *config.Env, app *laravel.App) Services {
	files := faces.Files{
		Library: env.String("ONNXRUNTIME_LIB", faces.DefaultFiles.Library),
		Models:  env.String("FACES_MODELS", faces.DefaultFiles.Models),
	}

	provider := env.Value("AI_PROVIDER", roast.Google, roast.ParseProvider)
	prefix := strings.ToUpper(string(provider))
	apiKey := cmp.Or(env.String(prefix+"_API_KEY"), env.String("AI_API_KEY"))
	return Services{
		LocalKioskToken: env.String("LOCAL_KIOSK_TOKEN"),
		Faces:           loadOnce(func() (faces.Finder, error) { return faces.New(files.Library, files.Models) }),
		FaceFiles:       files,
		Roasts: roast.NewWriter(roast.Config{
			Provider:  provider,
			APIKey:    apiKey,
			Model:     cmp.Or(env.String("AI_MODEL"), env.String(prefix+"_MODEL")),
			Reasoning: env.String("AI_REASONING"),
		}),
	}
}

// loadOnce is sync.OnceValues that doesn't keep an error.
func loadOnce[T any](load func() (T, error)) func() (T, error) {
	var mu sync.Mutex
	var loaded T
	var done bool

	return func() (T, error) {
		mu.Lock()
		defer mu.Unlock()
		if done {
			return loaded, nil
		}
		value, err := load()
		if err != nil {
			return value, err
		}
		loaded, done = value, true

		return loaded, nil
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
