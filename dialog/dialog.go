// Package dialog is the kit's modal and its confirmation.
package dialog

import (
	"html/template"

	live "github.com/paulmanoni/laravel-go-liveview"

	"github.com/paulmanoni/liveui/internal/icon"
)

// Dialog is a modal: a native <dialog> with a title and an optional
// description (slots), the body (its children) and an optional footer
// slot. It shows while the State given as :open is true, and closes
// itself: Escape, the ×, any [data-close] button in it and, with Backdrop
// "close", a click outside set that State false where its owner holds it,
// so no Close handler is needed. It stays open while a form in it is
// posting. The backdrop is static by default: a click outside only nudges
// the dialog.
//
//	<Dialog :open="Viewing"><slot:title>Permit</slot:title>…</Dialog>
type Dialog struct {
	live.Component
	// Size is sm, md (the default), lg, xl or full.
	Size string `default:"md"`
	// Backdrop is "static" (the default: a click outside doesn't close it)
	// or "close".
	Backdrop string           `default:"static"`
	Open     live.State[bool] `live:",show"`
	Children live.Node
	Footer   live.Node
	// Title and Description are <slot:title> and <slot:description>.
	Title       live.Node
	Description live.Node
	// BodyClass adds to the body's classes, such as p-0 for a document.
	BodyClass string
}

// Width is the dialog's width by its Size.
func (d *Dialog) Width() string {
	switch d.Size {
	case "sm":
		return "sm:max-w-md"
	case "lg":
		return "sm:max-w-2xl"
	case "xl":
		return "sm:max-w-4xl"
	case "full":
		return "sm:max-w-5xl"
	}
	return "sm:max-w-lg"
}

// CloseIcon is the × of the header.
func (d *Dialog) CloseIcon() template.HTML { return icon.SVG("close", "size-4.5") }
