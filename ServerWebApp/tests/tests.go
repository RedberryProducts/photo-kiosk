package tests

import (
	"image"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/faces"
	"app/services"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"AI_API_KEY":           "",
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	client := laraveltest.New(t, bootstrap.Options(), with...)
	FakeFaces(client)

	return client
}

// Faces is a face finder that returns the faces it's given, for every photo in turn.
type Faces struct {
	Photos [][]faces.Face
}

func (f *Faces) Find(image.Image) ([]faces.Face, error) {
	if len(f.Photos) == 0 {
		return nil, nil
	}
	found := f.Photos[0]
	f.Photos = f.Photos[1:]

	return found, nil
}

// FakeFaces makes the app find the given faces, one photo after another,
// instead of loading the real models. With none it finds nobody.
func FakeFaces(client *laraveltest.Client, photos ...[]faces.Face) *Faces {
	fake := &Faces{Photos: photos}
	services.From(client.Context()).Faces = func() (faces.Finder, error) { return fake, nil }

	return fake
}
