package commands

import (
	"context"

	"go.laravel.com/console"

	"app/faces"
	"app/services"
)

// FacesInstall downloads the face recognition models and ONNX Runtime.
type FacesInstall struct{}

func (*FacesInstall) Name() string { return "faces:install" }
func (*FacesInstall) Description() string {
	return "Download the face recognition models and ONNX Runtime"
}

func (*FacesInstall) Run(ctx context.Context, c *console.Console) error {
	c.Warn("The face models are licensed for non-commercial research only.")

	if err := faces.Install(ctx, services.From(ctx).FaceFiles, c.Info); err != nil {
		return err
	}

	c.Success("Face recognition is ready.")

	return nil
}
