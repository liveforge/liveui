package overlays

import (
	"context"
	"fmt"
	"strings"

	live "github.com/liveforge/laravel-go-liveview"

	"github.com/liveforge/liveui/components"
)

// Overlays shows Dialog, AlertDialog, DropdownMenu and Tabs on one order.
type Overlays struct {
	live.LiveComponent
	Editing  live.State[bool]
	Deleting live.State[bool]
	Tab      live.State[string]
	Product  string
	// Form is what the dialog shows: the order, then what was sent, so a
	// failed save keeps it.
	Form    ProductForm
	Deleted bool
	Log     []string
}

func (o *Overlays) Mount(ctx context.Context) error {
	o.Product = "Canvas tote"
	o.Tab.Set("details")
	return nil
}

func (o *Overlays) Edit(ctx context.Context) error {
	o.Form = ProductForm{Product: o.Product, Country: "de"}
	o.Editing.Set(true)
	return nil
}

// ProductForm is what the edit dialog sends.
type ProductForm struct {
	Product string `json:"product"`
	Country string `json:"country"`
	Ships   string `json:"ships"`
}

// Save keeps the dialog open with the error in place, or closes it.
func (o *Overlays) Save(ctx context.Context, f ProductForm) error {
	o.Form = f
	if strings.TrimSpace(f.Product) == "" {
		return live.Invalid("product", "Name the product.")
	}
	o.Product = f.Product
	o.Editing.Set(false)
	o.Log = append(o.Log, fmt.Sprintf("saved product=%q country=%s ships=%s", f.Product, f.Country, f.Ships))
	return live.Send(ctx, components.Toast{Title: "Order updated", Tone: components.Success})
}

func (o *Overlays) AskDelete(ctx context.Context) error {
	o.Deleting.Set(true)
	return nil
}

// Delete is the AlertDialog's confirm.
func (o *Overlays) Delete(ctx context.Context) error {
	o.Deleted = true
	o.Log = append(o.Log, "deleted")
	return nil
}

func (o *Overlays) Duplicate(ctx context.Context) error {
	o.Log = append(o.Log, "duplicated")
	return nil
}

// ShowHistory switches the tab from the server.
func (o *Overlays) ShowHistory(ctx context.Context) error {
	o.Tab.Set("history")
	return nil
}

func (o *Overlays) Countries() []components.Option {
	return []components.Option{{Value: "de", Label: "Germany"}, {Value: "jp", Label: "Japan"}, {Value: "ke", Label: "Kenya"}, {Value: "br", Label: "Brazil"}}
}
