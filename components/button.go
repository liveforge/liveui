package components

import (
	"html/template"

	live "github.com/liveforge/laravel-go-liveview"

	"github.com/liveforge/liveui/internal/icon"
)

// Button is a <button> in the kit's look. Its children are the label;
// <slot:icon> goes before it and <slot:trailing> after it. Attributes the
// caller adds (@click, name, value, form, data-close) land on the <button>.
//
// It shows a spinner by itself while its request runs: liveview marks the
// button (or, for a submit button, its form) aria-busy until the server
// answers. Loading is for work the server tracks beyond that.
//
//	<Button @click="Save">Save</Button>
//	<Button variant="outline" size="sm" data-close>Cancel</Button>
//	<Button variant="ghost" size="icon" aria-label="Edit"><slot:icon>…</slot:icon></Button>
//	<Button>Next<slot:trailing>…</slot:trailing></Button>
//
// A link drawn as a button is <a class="lu-button lu-button-outline">.
type Button struct {
	live.Component
	// Variant is primary (the default), secondary, outline, ghost,
	// destructive or link.
	Variant string `default:"primary"`
	// Size is sm, md (the default), lg or icon, a square for an icon alone.
	Size string `default:"md"`
	// Type is button (the default), submit or reset.
	Type     string `default:"button"`
	Disabled bool
	// Loading shows the spinner and disables the button until it is false
	// again, for work that outlasts the click's request.
	Loading bool
	// Icon (<slot:icon>) goes before the label, Trailing (<slot:trailing>)
	// after it.
	Icon     live.Node
	Trailing live.Node
	Children live.Node
}

// Classes are the button's classes by its variant and size.
func (b *Button) Classes() string {
	c := "lu-button"
	switch b.Variant {
	case "secondary", "outline", "ghost", "destructive", "link":
		c += " lu-button-" + b.Variant
	}
	switch b.Size {
	case "sm", "lg", "icon":
		c += " lu-button-" + b.Size
	}
	return c
}

// Spinner shows while the button is busy.
func (b *Button) Spinner() template.HTML { return icon.SVG("spinner", "lu-spinner") }
