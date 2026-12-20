package components_test

import (
	"testing"

	"github.com/liveforge/laravel-go-liveview/ui"
	"github.com/liveforge/liveui/components"
)

// The old names are ui's own types and values, so an app that hasn't
// moved still builds and passes them to ui.
func TestTheNamesAreUIs(t *testing.T) {
	var q ui.TableQuery = components.QueryOf(nil)
	var toast components.Toast = ui.Toast{Tone: components.Success}
	if q != ui.QueryOf(nil) || toast.Tone != ui.Success || components.FirstQuery != ui.FirstQuery {
		t.Fatal("aliases differ from ui")
	}
}
