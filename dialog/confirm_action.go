package dialog

import (
	"context"

	live "github.com/paulmanoni/laravel-go-liveview"
)

// ConfirmAction asks, in a SweetAlert, before it sends Method to Action (a
// delete, by default), and emits "success" once that is done. Its question
// is written as slots: the title as <slot:title>, the text as its
// children. It asks while the State given as :open is true; done or
// cancelled, it sets that State false, so no close handler is needed.
//
//	<ConfirmAction :open="Deleting" :action="Action" label="Delete" tone="destructive" @success="Deleted">
//	  <slot:title>Delete {{ Name }}?</slot:title>
//	  This can’t be undone.
//	</ConfirmAction>
type ConfirmAction struct {
	live.LiveComponent
	Action string `live:",required"`
	Method string `default:"delete"`
	Label  string `default:"Confirm"`
	// Tone is default, primary, success or destructive.
	Tone     string           `default:"default"`
	Open     live.State[bool] `live:",show"`
	Title    live.Node
	Children live.Node
}

// Done closes it and tells the caller the action was done.
func (c *ConfirmAction) Done(ctx context.Context) error {
	c.Open.Set(false)
	return live.Emit(ctx, "success")
}
