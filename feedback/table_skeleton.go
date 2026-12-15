package feedback

import live "github.com/paulmanoni/laravel-go-liveview"

// TableSkeleton is the placeholder of a table while its rows load: a
// toolbar bar and Rows rows.
type TableSkeleton struct {
	live.Component
	Rows int `default:"5"`
}

// Lines are its rows, for the template to range over.
func (s *TableSkeleton) Lines() []int { return make([]int, max(s.Rows, 1)) }
