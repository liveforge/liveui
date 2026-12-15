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
  <Input label="Email" name="email" type="email" required :error='error("email")' help="We'll send the receipt here." />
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

`label` · `name` · `type` (text by default) · `value` · `placeholder` · `help` · `error` · `required` · `disabled` · `read-only` · `prefix`, `suffix` (text inside the field's edges, such as `+255` or `TZS`) · `id` (from `name` by default). Other attributes (`autocomplete`, `min`, `@input`) land on the `<input>`. The label, hint and error are linked to the input for screen readers; an error replaces the hint and marks the field invalid.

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
