package feature

import (
	"strings"
	"testing"

	"app/tests"

	"github.com/liveforge/laravel-go-liveview/laravel/livetest"
	"github.com/liveforge/liveui/components"
)

func TestTheDialogEditsTheOrderAndKeepsWhatWasSentOnAnError(t *testing.T) {
	page := livetest.Visit(t, tests.New(t).Client, "/overlays").AssertOK()
	if page.Count("dialog.lu-dialog") != 0 {
		t.Fatal("a dialog is drawn before it opens")
	}
	page = page.Find("[data-edit]").Click()
	if page.Count("dialog.lu-dialog.lu-dialog-md") != 1 {
		t.Fatal("Edit didn't open the dialog")
	}
	page.AssertSee("Edit order")

	form := "#edit-order"
	page = page.Find("#lu-input-product").Fill(" ").
		Find("#lu-combobox-country").Fill("ke").
		Find(form).Submit()
	page.AssertInvalid("product").AssertSee("Name the product.")
	if page.Find("#lu-combobox-country option[selected]").Attr("value") != "ke" {
		t.Error("the country sent was lost on the error")
	}

	page = page.Find("#lu-input-product").Fill("Linen shirt").Find(form).Submit()
	page.AssertSent(components.Toast{Title: "Order updated", Tone: components.Success})
	if page.Count("dialog.lu-dialog") != 0 {
		t.Error("the dialog stayed after saving")
	}
	if !strings.Contains(page.Find("[data-product]").Text(), "Linen shirt") || !strings.Contains(page.Find("[data-log]").Text(), "country=ke") {
		t.Error("the save didn't reach the page")
	}
}

func TestTheAlertDialogConfirmsBeforeDeleting(t *testing.T) {
	page := livetest.Visit(t, tests.New(t).Client, "/overlays")
	page = page.Call("AskDelete")
	if page.Count("dialog.lu-alert-dialog[role=alertdialog]") != 1 {
		t.Fatal("the alert didn't open")
	}
	if page.Count(".lu-alert-dialog .lu-button-destructive") != 1 || page.Count(".lu-alert-dialog [data-close]") == 0 {
		t.Error("the alert's buttons")
	}
	page = page.Find(".lu-alert-dialog").Component().Call("Confirm")
	if page.Count("dialog.lu-alert-dialog") != 0 {
		t.Error("the alert stayed after confirming")
	}
	page.AssertSee("Deleted")
}

func TestTheMenuAndTabsRender(t *testing.T) {
	page := livetest.Visit(t, tests.New(t).Client, "/overlays")
	if page.Count(".lu-menu [role=menu] [role=menuitem]") != 4 || page.Count(".lu-menu a[role=menuitem][href]") != 1 {
		t.Error("menu items")
	}
	if page.Count(".lu-menu .lu-menu-danger") != 1 || page.Count(".lu-menu [role=menuitem][disabled]") != 1 {
		t.Error("the danger and disabled items")
	}
	// Each item's own <slot:icon>, inside the DropdownMenu's children.
	if n := page.Count(".lu-menu [role=menuitem] svg"); n != 3 {
		t.Errorf("items with an icon: %d", n)
	}
	page.Call("Duplicate").AssertSee("duplicated")

	if page.Count(".lu-tabs-line [role=tabpanel]") != 4 || page.Count(".lu-tabs-segment [role=tabpanel]") != 3 {
		t.Error("tab panels")
	}
	if page.Count("[role=tabpanel][data-disabled]") != 1 {
		t.Error("Returns isn't disabled")
	}
	page.AssertSee(`tab “details”`)
	page.Call("ShowHistory").AssertSee(`tab “history”`)
}
