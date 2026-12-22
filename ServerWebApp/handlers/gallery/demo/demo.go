package demo

import (
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

type sharedPhoto struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
}

type report struct {
	Number     *string `json:"number"`
	Venue      string  `json:"venue"`
	CapturedAt *string `json:"captured_at"`
}

type damage struct {
	ItemA      string `json:"item_a"`
	ItemB      string `json:"item_b"`
	Condition  string `json:"condition"`
	Repair     string `json:"repair"`
	Warranty   string `json:"warranty"`
	BrightSide string `json:"bright_side"`
}

var (
	reportNumber = "0257"
	capturedAt   = "2026-12-24T01:32:00"
	roast        = []string{"You booked a meeting.", "About having fewer meetings.", "Every Monday."}
	sampleDamage = damage{
		ItemA:      "One meeting",
		ItemB:      "Weekly repeat",
		Condition:  "You added a meeting to remove one.",
		Repair:     "Cancel Monday’s meeting. Goal reached.",
		Warranty:   "Void if we meet to celebrate.",
		BrightSide: "You just gave everyone an hour of Monday back.",
	}
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Gallery", inertia.Props{
		"photos": []sharedPhoto{
			{URL: urls.To(r, "/gallery/demo/before.jpg"), Filename: "before.jpg"},
			{URL: urls.To(r, "/gallery/demo/after.jpg"), Filename: "after.jpg"},
		},
		"people":         []any{},
		"findYourself":   nil,
		"roast":          roast,
		"report":         report{Number: &reportNumber, Venue: "Zeche", CapturedAt: &capturedAt},
		"damage":         sampleDamage,
		"galleryUrl":     nil,
		"fullGalleryUrl": nil,
		"faces":          nil,
		"guest":          nil,
		"previousUrl":    nil,
		"nextUrl":        nil,
	})
}
