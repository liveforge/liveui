# liveui (moved)

liveui is now part of liveview: its components are the `ui` package of
[laravel-go-liveview](https://github.com/liveforge/laravel-go-liveview),
released with the engine at one version from v0.22.0. This repository is
archived.

| | Before | Now |
|---|---|---|
| go.mod | `github.com/liveforge/liveui` | nothing more: `github.com/liveforge/laravel-go-liveview` |
| Go | `lu "github.com/liveforge/liveui/components"` | `"github.com/liveforge/laravel-go-liveview/ui"` (`ui.TableQuery`) |
| Registration | `_ "github.com/liveforge/liveui/components"` | nothing: `livelaravel.New` in the app's Packages brings the kit |
| Templates | `from "github.com/liveforge/liveui/components"` | `from "live/ui"` |
| CSS | `@import "liveui/css"` | `@import "laravel-go-liveview/ui/css"` |
| npm | `liveui` | nothing more: `laravel-go-liveview` |

Move an app with one command; it rewrites all of the above:

```sh
laravel live:upgrade
```

The last release, v0.7.0, keeps an app that hasn't moved building: its
`components` package is aliases of `ui`'s names, and its CSS imports
liveview's. Templates that still import
`github.com/liveforge/liveui/components` read it as `live/ui`.

The kit's docs are in [ui/README.md](https://github.com/liveforge/laravel-go-liveview/blob/main/ui/README.md).
