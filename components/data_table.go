package components

import (
	"context"
	"html/template"
	"net/url"
	"strconv"

	live "github.com/liveforge/laravel-go-liveview"

	"github.com/liveforge/liveui/internal/icon"
)

// Column is a header of a DataTable. A sortable one asks to sort by Key;
// Numeric aligns it (and its cells, given lu-num) to the right.
type Column struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Sortable bool   `json:"sortable,omitempty"`
	Numeric  bool   `json:"numeric,omitempty"`
	Class    string `json:"class,omitempty"`
}

// TableQuery is what a DataTable asks its owner to load: the search, the
// sort and the page. Load exactly that page, with Limit and Offset, and
// count the total: a DataTable never holds a whole table.
type TableQuery struct {
	Search  string `json:"search"`
	Sort    string `json:"sort"`
	Desc    bool   `json:"desc"`
	Page    int    `json:"page"`
	PerPage int    `json:"perPage"`
}

// FirstQuery is a table's query before the user asks for anything.
var FirstQuery = TableQuery{Page: 1, PerPage: 10}

// Limit and Offset are the query's page as SQL counts it.
func (q TableQuery) Limit() int  { return q.norm().PerPage }
func (q TableQuery) Offset() int { n := q.norm(); return (n.Page - 1) * n.PerPage }

func (q TableQuery) norm() TableQuery {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PerPage < 1 || q.PerPage > 100 {
		q.PerPage = FirstQuery.PerPage
	}
	return q
}

// QueryOf reads a TableQuery from a page's URL query (q, sort, dir, page,
// per_page), so a table's state survives a reload and can be linked.
func QueryOf(v url.Values) TableQuery {
	q := TableQuery{Search: v.Get("q"), Sort: v.Get("sort"), Desc: v.Get("dir") == "desc"}
	q.Page, _ = strconv.Atoi(v.Get("page"))
	q.PerPage, _ = strconv.Atoi(v.Get("per_page"))
	return q.norm()
}

// Values is the query as URL parameters, for live.PushPatch; the first
// page's defaults are left out.
func (q TableQuery) Values() url.Values {
	q = q.norm()
	v := url.Values{}
	set := func(k, s string) {
		if s != "" {
			v.Set(k, s)
		}
	}
	set("q", q.Search)
	set("sort", q.Sort)
	if q.Sort != "" && q.Desc {
		v.Set("dir", "desc")
	}
	if q.Page > 1 {
		v.Set("page", strconv.Itoa(q.Page))
	}
	if q.PerPage != FirstQuery.PerPage {
		v.Set("per_page", strconv.Itoa(q.PerPage))
	}
	return v
}

// DataTable is the frame of a table searched, sorted and paged on the
// server: a search box, headers that sort, the pager, rows per page and
// the empty state. Its owner draws the rows, one <tr> each, in the default
// slot, and loads them when the table emits "query" with a TableQuery:
//
//	<DataTable :columns="Columns" :query="Query" :total="Total" @query="Load">
//	  {{ for _, p := range Rows }}<tr><td>{{ p.Name }}</td>…</tr>{{ end }}
//	</DataTable>
//
// <slot:toolbar> holds buttons beside the title; <slot:header>,
// <slot:empty> and <slot:footer> replace the title, the empty state and
// the "Showing a–b of N" line.
type DataTable struct {
	live.LiveComponent
	Columns     []Column   `live:",required"`
	Query       TableQuery `live:",required"`
	Total       int
	Title       string
	Description string
	Searchable  bool   `default:"true"`
	Placeholder string `default:"Search…"`
	// Noun names the rows in the summary ("order", "orders" by itself).
	Noun       string `default:"row"`
	EmptyTitle string `default:"Nothing here yet"`
	EmptyText  string
	Sizes      []int
	Resizable  bool `default:"true"`
	Flush      bool // no outer border, for a table inside a Card
	Children   live.Node
	Toolbar    live.Node
	Header     live.Node
	Empty      live.Node
	Footer     live.Node
}

func (t *DataTable) Search(ctx context.Context, f struct{ Q string }) error {
	q := t.Query.norm()
	q.Search, q.Page = f.Q, 1
	return live.Emit(ctx, "query", q)
}

// SortBy sorts by the column: ascending, then descending, then not at all.
func (t *DataTable) SortBy(ctx context.Context, key string) error {
	q := t.Query.norm()
	switch {
	case q.Sort != key:
		q.Sort, q.Desc = key, false
	case !q.Desc:
		q.Desc = true
	default:
		q.Sort, q.Desc = "", false
	}
	q.Page = 1
	return live.Emit(ctx, "query", q)
}

func (t *DataTable) GoTo(ctx context.Context, page int) error {
	q := t.Query.norm()
	q.Page = min(max(page, 1), t.Last())
	return live.Emit(ctx, "query", q)
}

func (t *DataTable) Resize(ctx context.Context, f struct {
	PerPage int `live:"per_page"`
}) error {
	q := t.Query
	q.PerPage, q.Page = f.PerPage, 1
	return live.Emit(ctx, "query", q.norm())
}

func (t *DataTable) Page() int { return t.Query.norm().Page }
func (t *DataTable) Size() int { return t.Query.norm().PerPage }

func (t *DataTable) Last() int {
	if t.Total == 0 {
		return 1
	}
	return (t.Total + t.Size() - 1) / t.Size()
}

func (t *DataTable) From() int {
	if t.Total == 0 {
		return 0
	}
	return t.Query.Offset() + 1
}

func (t *DataTable) To() int { return min(t.Query.Offset()+t.Size(), t.Total) }

// Rows is the summary's noun for the total: "1 order", "12 orders".
func (t *DataTable) Rows() string {
	if t.Total == 1 {
		return t.Noun
	}
	return plural(t.Noun)
}

func plural(n string) string {
	if n == "" {
		return n
	}
	switch last := n[len(n)-1]; {
	case last == 'y' && len(n) > 1 && !isVowel(n[len(n)-2]):
		return n[:len(n)-1] + "ies"
	case last == 's' || last == 'x' || last == 'z' || len(n) > 1 && (n[len(n)-2:] == "ch" || n[len(n)-2:] == "sh"):
		return n + "es"
	}
	return n + "s"
}

func isVowel(b byte) bool { return b == 'a' || b == 'e' || b == 'i' || b == 'o' || b == 'u' }

// Pages is up to five page numbers around the current one.
func (t *DataTable) Pages() []int {
	last := t.Last()
	count := min(5, last)
	start := max(1, min(t.Page()-count/2, last-count+1))
	pages := make([]int, count)
	for i := range pages {
		pages[i] = start + i
	}
	return pages
}

func (t *DataTable) Prev() int { return max(t.Page()-1, 1) }
func (t *DataTable) Next() int { return min(t.Page()+1, t.Last()) }

func (t *DataTable) SizeOptions() []int {
	if len(t.Sizes) > 0 {
		return t.Sizes
	}
	return []int{10, 25, 50, 100}
}

// Sorted is a column's aria-sort, "" unless the table is sorted by it.
func (t *DataTable) Sorted(key string) string {
	switch {
	case t.Query.Sort != key || key == "":
		return ""
	case t.Query.Desc:
		return "descending"
	}
	return "ascending"
}

// SortIcon is the arrow of a sortable column's header.
func (t *DataTable) SortIcon(key string) template.HTML {
	switch t.Sorted(key) {
	case "ascending":
		return icon.SVG("arrow-up", "lu-sort lu-sort-on")
	case "descending":
		return icon.SVG("arrow-down", "lu-sort lu-sort-on")
	}
	return icon.SVG("chevrons-up-down", "lu-sort")
}

func (t *DataTable) Glyph(name string) template.HTML { return icon.SVG(name, "") }
