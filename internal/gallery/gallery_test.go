package gallery

import (
	"net/http"
	"strings"
	"testing"

	live "github.com/paulmanoni/laravel-go-liveview"
	"github.com/paulmanoni/laravel-go-liveview/livetest"
)

func visit(t *testing.T) *livetest.Page {
	t.Helper()
	lv, err := live.New(live.Config{Vite: true})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", lv.Page(func() any { return &Gallery{} }))
	mux.Handle("/_live/", lv.Runtime())
	return livetest.New(t, mux).Visit("/")
}

func TestTheGalleryDrawsEachComponent(t *testing.T) {
	page := visit(t)
	for _, want := range []string{
		`class="lu-menu-trigger"`, `role="menu" class="lu-menu"`, ">Approved</span>",
		"No items", "Add one to see it here.",
		"View sample",
	} {
		page.AssertSee(want)
	}
	if n := page.Count(".animate-pulse"); n != 4 {
		t.Errorf("TableSkeleton rows=3 draws %d bars, want 4 (the toolbar and 3 rows)", n)
	}
	if page.Count("dialog") != 0 {
		t.Error("a dialog is drawn while closed")
	}
}

func TestTheDialogShowsWhileItsStateIsTrue(t *testing.T) {
	page := visit(t).Find("[data-open-dialog]").Click()
	d := page.Find("dialog.lu-dialog")
	if !strings.Contains(d.Attr("class"), "sm:max-w-md") || d.Attr("data-backdrop") != "static" {
		t.Errorf("dialog: class %q, backdrop %q", d.Attr("class"), d.Attr("data-backdrop"))
	}
	page.AssertSee("Edit profile").AssertSee("Changes save when you press Save.").AssertSee("The dialog's body.")
}

func TestConfirmActionCarriesItsQuestion(t *testing.T) {
	page := visit(t).Find("[data-delete]").Click()
	q := page.Find("[data-lu-confirm-action]")
	if !strings.Contains(q.Text(), "Delete this item?") || !strings.Contains(q.Text(), "This can’t be undone.") {
		t.Errorf("question: %q", q.Text())
	}
}

func TestTheDocumentViewerOpensTheDocument(t *testing.T) {
	page := visit(t).Find("[data-lu-document-viewer] button").Click()
	if src := page.Find("iframe").Attr("src"); src != "/gallery/sample.pdf" {
		t.Errorf("iframe src %q", src)
	}
	page.AssertSee("Open in new tab")
}
