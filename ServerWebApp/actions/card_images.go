package actions

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"path"
	"strings"

	"golang.org/x/image/draw"

	"go.laravel.com/storage"

	"app/models"
)

// cardWidth is how wide a gallery card's photo is stored: twice a phone card's width, a tenth of the original's bytes.
const cardWidth = 720

// CardImage returns the path of a photo's small copy for gallery cards, making it the first time it is asked for.
func CardImage(ctx context.Context, photo models.Photo) (string, error) {
	name := strings.TrimSuffix(path.Base(photo.StoragePath), path.Ext(photo.StoragePath))
	card := "cards/" + name + ".jpg"
	if exists, err := storage.Exists(ctx, card); err != nil || exists {
		return card, err
	}

	contents, err := storage.Get(ctx, photo.StoragePath)
	if err != nil {
		return "", err
	}
	img, err := decodeImage(contents)
	if err != nil {
		return "", err
	}
	bounds := img.Bounds()
	if bounds.Dx() > cardWidth {
		small := image.NewRGBA(image.Rect(0, 0, cardWidth, bounds.Dy()*cardWidth/bounds.Dx()))
		draw.ApproxBiLinear.Scale(small, small.Bounds(), img, bounds, draw.Src, nil)
		img = small
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 82}); err != nil {
		return "", err
	}

	return card, storage.Put(ctx, card, out.Bytes())
}
