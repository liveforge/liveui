# liveui

Components for [laravel-go-liveview](https://github.com/liveforge/laravel-go-liveview): **Button** and **Input**, more to come. They're live components with their templates and styles, so a page uses them like its own.

## Install

```sh
go get github.com/liveforge/liveui
npm install github:liveforge/liveui
```

In the app's stylesheet, after Tailwind:

```css
@import "tailwindcss";
@import "liveui/css/theme.css"; /* default colours; leave out when the app has shadcn tokens */
@import "liveui/css";
```

Import a component in a template by its package and name, and the package once in Go so it registers:

```html
<script setup>
  import Button from "github.com/liveforge/liveui/components"
  import Input from "github.com/liveforge/liveui/components"
</script>

<form @submit="Save">
  <Input label="Email" name="email" type="email" required help="We'll send the receipt here." />
  <Button type="submit">Save</Button>
</form>
```

```go
import _ "github.com/liveforge/liveui/components"
```

To change a component as the app's own, copy it in: `laravel live:add button` (`--list`, `--dry-run`).

## Button

`variant` primary (default), secondary, outline, ghost, destructive, link · `size` sm, md, lg, icon · `type` button (default), submit, reset · `disabled` · `loading` · `<slot:icon>` before the label, `<slot:trailing>` after it. Other attributes (`@click`, `name`, `value`, `data-close`) land on the `<button>`.

A button shows a spinner by itself while its request runs (liveview marks it `aria-busy`), and a submit button while its form sends. `loading` holds the spinner for work the server tracks beyond the click.

## Input

`label` · `name` · `type` (text, email, password, number, tel, url, search, date) · `value` · `placeholder` · `help` · `error` · `no-error` · `bag` · `required` · `disabled` · `read-only` · `prefix`, `suffix` (text inside the field's edges, such as `+255` or `TZS`) · `id` (from `name` by default). Other attributes (`autocomplete`, `min`, `@input`) land on the `<input>`. The label, hint and error are linked to the input for screen readers; an error replaces the hint and marks the field invalid.

An Input shows the form's error for its `name` by itself, from validation or the handler's `live.Invalid`: no `error` to pass. `error="…"` sets one by hand and wins, `no-error` turns it off, and `bag="login"` reads a named form's errors. With liveview v0.20.0 or later, editing the field also clears its error until the next submit, and a failed submit focuses the first invalid field.

## DatePicker

`mode` date (default), datetime, time, month, year · `name` · `value` · `min`, `max` · `minute-step` (5) · `placeholder` · `required` · `disabled` · `read-only`. Input draws one for `type="date"`, `datetime`, `time`, `month` and `year`.

Without JavaScript it is the browser's own field. With it, it is a text box that takes what people type (`15/12/2026`, `15/12/2026 2:30 pm`, `14:30`, `Dec 2026`, `2026`) and opens a calendar, month, year or clock panel; arrows, PageUp/PageDown, Home/End and Escape work in the panel, and days outside `min`..`max` can't be picked. The form always sends ISO (`2026-12-15`, `2026-12-15T14:30`, `14:30`, `2026-12`, `2026`), and `value`, `min` and `max` are written the same way. Needs liveview v0.20.0 or later, which ships a kit's component scripts.

## Examples

`examples/` is a Laravel for Go app with a page for each component in each of its variants and states, and tests for them:

```sh
cd examples
npm install && npm run build
go run . serve        # http://localhost:8000
go test ./tests/...
```

## Versions

One tag, `vX.Y.Z`, versions the Go module and the npm package (`github:liveforge/liveui#vX.Y.Z`). `laravel live:upgrade` moves liveui with liveview.
