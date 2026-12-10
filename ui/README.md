[![Go Doc][godoc-image]][godoc-url]

# ui

Package `ui` provides a UI interface and default implementation for
printing styled output with configurable verbosity in command-line applications.

It supports configurable **verbosity levels** and a range of color and formatting **styles**. 

## Quick Start

```go
package main

import "github.com/neatplatform/craft/ui"

func main() {
  u := ui.New(1)

  u.Printf("Hello, %s!", "World")
  u.V(1).Printf("Hello, %s!", "World")
  u.Style(ui.Green).Printf("Hello, %s!", "World")
  u.V(2).Style(ui.Green).Printf("Hello, %s!", "World") // not printed at level 1
}
```

## Verbosity

  - A UI is created with a verbosity level.
  - `V` returns a UI that prints at a given verbosity, and a message is
    printed only if its verbosity is less than or equal to the UI level.
  - Messages printed without `V` have verbosity 0, and a negative level silences all output.
  - `V` and `Style` return new UIs with the same level as the UI they were derived from.
  - The level can be read with `Level()`.

The level is set once with `New` and cannot be changed afterwards.
This package is meant for short-lived command-line tools, not as a logger for long-running processes.

## Combining Styles

A `Style` is a slice of ANSI codes (`[]ANSICode`), and all of its codes are applied together.
To combine styles, put more codes in the slice.

You can mix text attributes, foreground colors, and background colors in a single style literal:

```go
u.Style(ui.Style{ui.Bold, ui.FgGreen}).Printf("Build succeeded")
u.Style(ui.Style{ui.Italic, ui.Underline, ui.FgYellow}).Printf("Deprecated flag: %s", "--legacy")
u.Style(ui.Style{ui.Bold, ui.FgWhite, ui.BgRed}).Printf("Deploy failed: %s", "timeout")
```

Predefined styles (`ui.Red`, `ui.Green`, ...) and generated styles
(`ui.Fg256Color`, `ui.Bg256Color`, `ui.FgTrueColor`, `ui.BgTrueColor`) can be combined with `append`:

```go
boldRed := append(ui.Style{ui.Bold}, ui.Red...)
u.Style(boldRed).Printf("Bold red text")

pinkOnGray := append(ui.FgTrueColor(0xFF0054), ui.Bg256Color(236)...)
u.Style(pinkOnGray).Printf("True-color foreground on a 256-color background")

fancy := append(ui.Style{ui.Bold, ui.Italic, ui.BgBlack}, ui.FgTrueColor(0x00AAFF)...)
u.Style(fancy).Printf("Bold italic blue on black")
```

Combined styles can be declared once and reused:

```go
var (
  title   = ui.Style{ui.Bold, ui.Underline, ui.FgCyan}
  success = ui.Style{ui.Bold, ui.FgGreen}
  muted   = ui.Style{ui.Faint, ui.Italic}
  danger  = ui.Style{ui.Bold, ui.FgWhite, ui.BgRed}
)

u := ui.New(1)

u.Style(title).Printf("Release v%s", "1.2.0")
u.Style(muted).Printf("Resolved %d dependencies", 42)
u.Style(success).Printf("Published %d artifacts", 3)
u.Style(danger).Printf("Rollback required")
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
