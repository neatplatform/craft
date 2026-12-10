[![Go Doc][godoc-image]][godoc-url]

# ui

Package `ui` provides a UI interface and default implementation for
printing styled, leveled output in command-line applications.

It supports configurable **verbosity levels** and a range of color and formatting **styles**. 

## Quick Start

```go
package main

import "github.com/neatplatform/craft/ui"

func main() {
  u := ui.New(ui.Info)
  u.Infof(ui.Green, "Hello, %s!", "World")
}
```

## Combining Styles

A `Style` is a slice of ANSI codes (`[]ANSICode`), and all of its codes are applied together.
To combine styles, put more codes in the slice.

You can mix text attributes, foreground colors, and background colors in a single style literal:

```go
u.Infof(ui.Style{ui.Bold, ui.FgGreen}, "Build succeeded")
u.Warnf(ui.Style{ui.Italic, ui.Underline, ui.FgYellow}, "Deprecated flag: %s", "--legacy")
u.Errorf(ui.Style{ui.Bold, ui.FgWhite, ui.BgRed}, "Deploy failed: %s", "timeout")
```

Predefined styles (`ui.Red`, `ui.Green`, ...) and generated styles
(`ui.Fg256Color`, `ui.Bg256Color`, `ui.FgTrueColor`, `ui.BgTrueColor`) can be combined with `append`:

```go
boldRed := append(ui.Style{ui.Bold}, ui.Red...)
u.Infof(boldRed, "Bold red text")

pinkOnGray := append(ui.FgTrueColor(0xFF0054), ui.Bg256Color(236)...)
u.Infof(pinkOnGray, "True-color foreground on a 256-color background")

fancy := append(ui.Style{ui.Bold, ui.Italic, ui.BgBlack}, ui.FgTrueColor(0x00AAFF)...)
u.Infof(fancy, "Bold italic blue on black")
```

Combined styles can be declared once and reused:

```go
var (
  title   = ui.Style{ui.Bold, ui.Underline, ui.FgCyan}
  success = ui.Style{ui.Bold, ui.FgGreen}
  muted   = ui.Style{ui.Faint, ui.Italic}
  danger  = ui.Style{ui.Bold, ui.FgWhite, ui.BgRed}
)

u := ui.New(ui.Debug)

u.Infof(title, "Release v%s", "1.2.0")
u.Debugf(muted, "Resolved %d dependencies", 42)
u.Infof(success, "Published %d artifacts", 3)
u.Errorf(danger, "Rollback required")
```

A few notes:

  - When using `append`, start from your own slice (e.g. `ui.Style{ui.Bold}`)
    rather than a package-level style like `ui.Red`, so shared styles are never modified.
  - Multi-part codes such as 256-color and true-color stay together,
    so they can be mixed freely with other codes.
  - If two codes set the same property (e.g. `ui.FgRed` and `ui.FgBlue`),
    the terminal applies the last one.


[godoc-url]: https://pkg.go.dev/github.com/neatplatform/craft/ui
[godoc-image]: https://pkg.go.dev/badge/github.com/neatplatform/craft/ui
