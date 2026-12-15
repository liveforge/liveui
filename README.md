# liveui

Reusable components for [laravel-go-liveview](https://github.com/paulmanoni/laravel-go-liveview):

| Package | Components |
|---|---|
| `github.com/paulmanoni/liveui/dialog` | `Dialog` (a modal), `ConfirmAction` (asks, then sends a request) |
| `github.com/paulmanoni/liveui/menu` | `RowMenu` (a row's actions popover) |
| `github.com/paulmanoni/liveui/feedback` | `EmptyState`, `TableSkeleton` |
| `github.com/paulmanoni/liveui/document` | `DocumentViewer` (a document in the dialog) |

Badges are CSS: `<span class="lu-badge lu-badge-success">Approved</span>`
(neutral, info, warning, success, danger).

liveui is one repository that is both a Go module (the components and
their templates) and an npm package (their scripts and styles), at the
same version. It needs laravel-go-liveview v0.18.12 or later, with Vite
and Tailwind v4.

## Install

Go:

```sh
go get github.com/paulmanoni/liveui@main
```

npm:

```sh
npm install github:paulmanoni/liveui#main
```

In `resources/css/app.css`, after Tailwind:

```css
@import "tailwindcss";
@import "liveui/css/theme.css"; /* only if the app has no shadcn colour tokens */
@import "liveui/css";
```

`liveui/css` uses the shadcn tokens (`background`, `foreground`,
`primary`, `muted`, `popover`, `border`, `ring`, `destructive` and their
`-foreground` pairs); `theme.css` supplies defaults for an app without
them.

Import each package you use once in Go, so its components register. A
blank import is enough, for example in `handlers/pages/live.go`:

```go
import (
	_ "github.com/paulmanoni/liveui/dialog"
	_ "github.com/paulmanoni/liveui/menu"
)
```

## Use

A template imports a component by its Go package and name:

```html
<main>
  <script setup>
    import Dialog from "github.com/paulmanoni/liveui/dialog"
  </script>

  <button class="lu-button" @click="Show">Edit</button>
  <Dialog :open="Showing" size="sm">
    <slot:title>Edit profile</slot:title>
    <slot:description>Changes save when you press Save.</slot:description>
    …the body…
    <slot:footer>
      <button type="button" class="lu-button-secondary" data-close>Cancel</button>
    </slot:footer>
  </Dialog>
</main>
```

```go
type Profile struct {
	live.LiveComponent
	Showing live.State[bool]
}

func (p *Profile) Show(context.Context) error { p.Showing.Set(true); return nil }
```

The dialog closes itself (Escape, its ×, a `data-close` button) by
setting `Showing` false; no Close handler is needed.

If the app has a component of the same name, import the kit's with
`Liveui` in front: `import LiveuiDialog from "github.com/paulmanoni/liveui/dialog"`.

`internal/gallery/gallery.html` uses every component.

### ConfirmAction

```html
<ConfirmAction :open="Deleting" :action="DeleteURL" label="Delete" tone="destructive" @success="Deleted">
  <slot:title>Delete {{ Name }}?</slot:title>
  This can’t be undone.
</ConfirmAction>
```

It asks in a SweetAlert, sends `method` (delete by default) to `action`
with the XSRF header, shows a 422's message in the alert, and emits
`success` when done.

### RowMenu

```html
<RowMenu>
  <a href="…" class="lu-menu-item lu-menu-item-primary">View</a>
  <button type="button" class="lu-menu-item" @click="Edit(row.ID)">Edit</button>
  <div class="lu-menu-separator"></div>
  <button type="button" class="lu-menu-item lu-menu-item-destructive" @click="Delete(row.ID)">Delete</button>
</RowMenu>
```

### EmptyState, TableSkeleton, DocumentViewer

```html
<EmptyState title="No permits" text="Register one to see it here." />
<TableSkeleton rows="5" />
<DocumentViewer :src="PdfURL" title="Permit" label="View permit" variant="link" />
```

## Develop

```sh
go test ./...
```

The tests render `internal/gallery`.
