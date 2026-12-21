package camerapreview

import (
	"fmt"
	"io"

	"go.laravel.com/web"

	"app/services"
)

const boundary = "frame"

func Show(r *web.Request) *web.Response {
	return web.Stream(func(w io.Writer) error {
		frames, leave := services.From(r).Camera.Watch(r)
		defer leave()

		for {
			select {
			case frame := <-frames:
				if _, err := fmt.Fprintf(w, "--%s\r\nContent-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n", boundary, len(frame)); err != nil {
					return err
				}
				if _, err := w.Write(frame); err != nil {
					return err
				}
				if _, err := io.WriteString(w, "\r\n"); err != nil {
					return err
				}
			case <-r.Done():
				return nil
			}
		}
	}).
		WithHeader("Content-Type", "multipart/x-mixed-replace; boundary="+boundary).
		WithHeader("Cache-Control", "no-store")
}
