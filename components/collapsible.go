package components

import (
	"html/template"

	live "github.com/liveforge/laravel-go-liveview"

	"github.com/liveforge/liveui/internal/icon"
)

// Collapsible shows and hides its children under a trigger: the Title,
// or <slot:trigger> for richer content. It is the browser's <details>, so
// it opens without JavaScript and the browser's find-in-page opens it.
// Open opens it from the server; what the user opened stays open while
// the page updates.
//
//	<Collapsible title="Shipping details">…</Collapsible>
type Collapsible struct {
	live.Component
	Title    string
	Open     bool `json:"open"`
	Trigger  live.Node
	Children live.Node
}

// Chevron turns as the collapsible opens.
func (c *Collapsible) Chevron() template.HTML {
	return icon.SVG("chevron-down", "lu-collapsible-chevron")
}
