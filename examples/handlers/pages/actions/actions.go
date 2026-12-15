package actions

import (
	"context"

	live "github.com/liveforge/laravel-go-liveview"

	"github.com/liveforge/liveui/components"
)

// Actions shows ButtonGroup, Collapsible, Tooltip and the Toaster, with
// handlers that send toasts.
type Actions struct {
	live.LiveComponent
	View  string
	Rules bool
}

func (a *Actions) Show(ctx context.Context, view string) error {
	a.View = view
	return nil
}

func (a *Actions) Send(ctx context.Context) error {
	return live.Send(ctx, components.Toast{Title: "Invoice sent", Description: "The customer will get it by email.", Tone: components.Success})
}

func (a *Actions) Fail(ctx context.Context) error {
	return live.Send(ctx, components.Toast{Title: "Couldn't reach the payment provider", Description: "Nothing was charged. Try again in a minute.", Tone: components.Danger})
}

func (a *Actions) Note(ctx context.Context) error {
	return live.Send(ctx, components.Toast{Title: "Draft saved"})
}

// ToggleRules opens or closes the rules from the server.
func (a *Actions) ToggleRules(ctx context.Context) error {
	a.Rules = !a.Rules
	return nil
}

func (a *Actions) Current() string {
	if a.View == "" {
		return "list"
	}
	return a.View
}

// Pressed is a view button's aria-pressed.
func (a *Actions) Pressed(view string) components.Toggle {
	if a.Current() == view {
		return components.On
	}
	return components.Off
}
