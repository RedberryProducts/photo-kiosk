package services

import (
	"context"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/faces"
	"app/roast"
)

type Services struct {
	// Faces loads the face models the first time it is called, since they
	// take a second and a few hundred megabytes; it returns the same
	// recognizer after that.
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

	return Services{
		Faces:     sync.OnceValues(func() (faces.Finder, error) { return faces.New(files.Library, files.Models) }),
		FaceFiles: files,
		Roasts: roast.NewWriter(roast.Config{
			Provider:  env.Value("AI_PROVIDER", roast.Google, roast.ParseProvider),
			APIKey:    env.String("AI_API_KEY", ""),
			Model:     env.String("AI_MODEL", ""),
			Reasoning: env.String("AI_REASONING", ""),
		}),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
