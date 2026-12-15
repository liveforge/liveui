# liveui

A kit of reusable components for [laravel-go-liveview](https://github.com/paulmanoni/laravel-go-liveview). Apps import them by Go package (`import Dialog from "github.com/paulmanoni/liveui/dialog"`) or copy them in with `live add`.

One repository is two packages at the same version:

- **The Go module** `github.com/paulmanoni/liveui`: each component's struct and its `.html` template, registered when an app imports the package.
- **The npm package** `liveui`: the components' scripts (`js/`), styles (`css/`) and `live-kit.json`, which tells liveview's Vite plugin this is a kit.

## Layout

- `dialog/`, `menu/`, `feedback/`, `document/`: components, grouped by domain. A package holds a few related components, not one each.
- `internal/icon`: the SVG icons the components draw. Kit templates can't rely on an app's `icon` helper, so a component exposes a method returning `icon.SVG(...)`.
- `internal/gallery`: a page using every component. The tests render it; keep it showing each component and each of its states.
- `js/`: scripts the templates' `<script setup>` load, by relative path (`../js/dialog`).
- `css/liveui.css`: the components' classes. `css/theme.css` supplies default colour tokens for apps without their own.

## Rules

- **Components follow liveview's rules.** Each is a struct embedding `live.Component` or `live.LiveComponent`, with `<name>.html` beside it in the same package.
- **Registration files:** every package commits a `zz_live_register.go` (`//go:embed *.html`, `_live.Files`, one `_live.Register[T]()` per component). Add the new type there when you add a component; nothing generates it in this repo.
- **Template syntax:** write templates in liveview's Go syntax (`{{ Title }}`, `{{ if Footer != "" }}`, `{{ for _, x := range Items }}`, `:open="Open"`).
- **One root element.** A `<script setup>` goes inside the template's root element.
- **Imports:**
  - A kit template imports another kit component by Go package: `import Dialog from "github.com/paulmanoni/liveui/dialog"`. Never use `@/` paths, which mean the app's root.
  - Scripts import each other by relative path. npm packages they need (sweetalert2) go in `package.json` `dependencies`.
- **Text is the caller's.** Titles, descriptions and button labels a dialog shows are slots (`<slot:title>`, `<slot:description>`, `<slot:footer>`) or props, never strings built in Go.
- **State:** what holds a component open is a `live.State[bool]` passed as `:open`, tagged `live:",show"`. The component closes itself by setting it false (the script's `set("open", false)`), so callers write no Close handler.
- **Styling:**
  - Classes the kit defines start with `lu-` (`lu-dialog`, `lu-menu-item`, `lu-badge-success`), so they can't clash with an app's own.
  - Colours come from the shadcn tokens (`background`, `foreground`, `primary`, `muted`, `popover`, `border`, `ring`, `destructive` and their `-foreground` pairs), never hard-coded hex. A token a new style needs goes into `css/theme.css` too.
  - `css/liveui.css` lists each component folder with `@source`, so Tailwind sees the classes its templates use: add a new folder there.
- **No app concerns.** No feature flags, permissions, routes or Laravel types in the kit. The app decides whether to draw a component and passes URLs as props.
- **Copyable.** `live add` copies a package with the packages it imports from the kit and the scripts its templates load, then rewrites the kit's import paths. Keep each package self-contained apart from those imports, and don't reach into another package's files.
- **Comments:** keep them few, for a non-obvious why; doc comments on exported types say what the component is and show its use.

## Versions

- `go.mod` requires the oldest laravel-go-liveview the kit works with. Raise it only when a component needs something newer.
- A release is one tag, `vX.Y.Z`, for both halves: the Go module and the npm package (installed as `github:paulmanoni/liveui#vX.Y.Z`). Keep `package.json`'s `version` in step with the tag.

## Checks

```sh
gofmt -l .
go vet ./...
go test ./...
npm pack --dry-run
```

The tests render `internal/gallery` with `livetest` and `Config{Vite: true}`, since the kit's scripts are TypeScript. A change to a script or the CSS is checked in a real app: install the kit from a packed tarball (`npm pack`, then `npm install <tgz>`; a `file:` link makes Vite resolve the kit's own imports from outside `node_modules`), then run `npm run build` and open the page.
