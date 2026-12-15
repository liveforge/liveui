// Package document shows documents in the kit's dialog.
package document

import (
	"context"
	"html/template"

	live "github.com/paulmanoni/laravel-go-liveview"

	"github.com/paulmanoni/liveui/internal/icon"
)

// DocumentViewer is a button that shows a document, such as a PDF, in
// the kit's dialog instead of a new tab, with a link to open it in one.
// Src is the document's URL.
type DocumentViewer struct {
	live.LiveComponent
	Src   string `live:",required"`
	Title string
	Label string `default:"View document"`
	// Variant is "button" (the default) or "link".
	Variant string `default:"button"`
	Open    live.State[bool]
}

// Heading is the dialog's title: Title, else the button's label.
func (d *DocumentViewer) Heading() string {
	if d.Title != "" {
		return d.Title
	}
	return d.Label
}

// Icon is the button's document icon.
func (d *DocumentViewer) Icon() template.HTML { return icon.SVG("document", "") }

// Show opens the dialog.
func (d *DocumentViewer) Show(context.Context) error { d.Open.Set(true); return nil }
