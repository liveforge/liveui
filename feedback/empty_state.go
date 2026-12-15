// Package feedback is the kit's empty and loading states.
package feedback

import live "github.com/paulmanoni/laravel-go-liveview"

// EmptyState is what a list shows with nothing in it.
type EmptyState struct {
	live.Component
	Title string
	Text  string
}
