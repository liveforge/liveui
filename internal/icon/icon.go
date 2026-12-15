// Package icon draws the few icons the kit's components use, so a kit
// template needs no icon helper from the app.
package icon

import (
	"fmt"
	"html/template"
)

var paths = map[string]string{
	"spinner": `<path fill="none" stroke="currentColor" stroke-linecap="round" stroke-width="2" d="M12 3a9 9 0 1 0 9 9"/>`,
}

// SVG is the named icon, 1em square unless class sizes it.
func SVG(name, class string) template.HTML {
	return template.HTML(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="1em" height="1em" class="%s" aria-hidden="true">%s</svg>`,
		template.HTMLEscapeString(class), paths[name]))
}
