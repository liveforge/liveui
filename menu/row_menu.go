// Package menu is the kit's popover menus.
package menu

import (
	"html/template"

	live "github.com/paulmanoni/laravel-go-liveview"

	"github.com/paulmanoni/liveui/internal/icon"
)

// RowMenu is the actions button of a table row. It opens a popover above
// the page, so a table's scroll box can't clip it. The caller gives the
// items, links or buttons with the lu-menu-item class, so their events are
// its own; lu-menu-separator divides groups, lu-menu-item-primary marks the
// main action and lu-menu-item-destructive a dangerous one.
type RowMenu struct {
	live.Component
	Label    string `default:"Actions"`
	Children live.Node
}

// Icon is the trigger's ⋮.
func (m *RowMenu) Icon() template.HTML { return icon.SVG("more-vertical", "size-4") }
