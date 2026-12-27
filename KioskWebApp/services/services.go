package services

import (
	"context"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/camera"
	"app/cloud"
	"app/printer"
)

type Services struct {
	Server  Server
	Cloud   *cloud.Client
	Photos  *cloud.Queue
	Printer *printer.Printer
	Camera  *camera.Camera
}

type Server struct {
	URL    string
	Token  string
	Socket string
}

func New(env *config.Env, app *laravel.App) Services {
	scheme := "ws"
	if env.String("REVERB_SCHEME", "http") == "https" {
		scheme = "wss"
	}

	server := Server{
		URL:   strings.TrimRight(env.String("SERVER_URL"), "/"),
		Token: env.String("KIOSK_TOKEN"),
	}
	if key := env.String("REVERB_APP_KEY"); key != "" {
		server.Socket = fmt.Sprintf("%s://%s:%d/app/%s?protocol=7&client=memogram-kiosk&version=1.0",
			scheme,
			env.String("REVERB_HOST", "localhost"),
			env.Int("REVERB_PORT", 8080),
			key,
		)
	}

	receipts := printer.New(env.String("PRINTER_DEVICE", "/dev/usb/lp0"), env.String("PRINTER_QUEUE"))
	receipts.JobFile = env.String("PRINTER_JOB_FILE")

	client := cloud.NewClient(server.URL, server.Token, env.String("GALLERY_URL"))
	return Services{
		Server:  server,
		Cloud:   client,
		Photos:  cloud.NewQueue(env.String("PHOTO_QUEUE_DIR", "storage/photo-queue"), client),
		Printer: receipts,
		Camera:  camera.New(env.String("CAMERA_COMMAND", "gphoto2")),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
