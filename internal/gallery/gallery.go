// Package gallery is a page that uses each of the kit's components, for
// the kit's tests and as an example of their use.
package gallery

import (
	"context"

	live "github.com/paulmanoni/laravel-go-liveview"

	_ "github.com/paulmanoni/liveui/dialog"
	_ "github.com/paulmanoni/liveui/document"
	_ "github.com/paulmanoni/liveui/feedback"
	_ "github.com/paulmanoni/liveui/menu"
)

// Gallery shows each component.
type Gallery struct {
	live.LiveComponent
	Showing  live.State[bool]
	Deleting live.State[bool]
	Deleted  int
}

func (g *Gallery) Show(context.Context) error   { g.Showing.Set(true); return nil }
func (g *Gallery) Delete(context.Context) error { g.Deleting.Set(true); return nil }

// Removed counts what ConfirmAction reports done.
func (g *Gallery) Removed(context.Context) error { g.Deleted++; return nil }
