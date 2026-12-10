package ui_test

import (
	"time"

	"github.com/neatplatform/craft/ui"
)

// A derived UI can be stored and reused.
// It has the same level as the UI it was derived from.
func Example_derivedUI() {
	u := ui.New(1)
	debug := u.V(1).Style(ui.Style{ui.Faint, ui.Italic})
	trace := u.V(2).Style(ui.Style{ui.Faint})

	debug.Printf("Printed at level 1")
	trace.Printf("Not printed at level 1")
}

// A Style is a slice of ANSI codes, so a style literal can mix
// text attributes, foreground colors, and background colors.
func Example_styleLiteral() {
	u := ui.New(0)

	u.Style(ui.Style{ui.Bold, ui.FgGreen}).Printf("Build succeeded")
	u.Style(ui.Style{ui.Italic, ui.Underline, ui.FgYellow}).Printf("Deprecated flag: %s", "--legacy")
	u.Style(ui.Style{ui.Bold, ui.FgWhite, ui.BgRed}).Printf("Deploy failed: %s", "timeout")
}

// FgTrueColor and BgTrueColor create 24-bit RGB colors from hex values like 0xRRGGBB.
// They return a new Style on every call, so they can combine with append.
func Example_rgbColors() {
	u := ui.New(0)

	// Foreground RGB color
	u.Style(ui.FgTrueColor(0xFF0054)).Printf("Now: %s", time.Now())

	// Background RGB color
	u.Style(ui.BgTrueColor(0x1E3A8A)).Printf("Text on a dark blue background")

	// Foreground and background RGB colors combined
	fgOnBg := append(ui.FgTrueColor(0xFFD700), ui.BgTrueColor(0x2D2D2D)...)
	u.Style(fgOnBg).Printf("Gold text on a charcoal background")

	// Background RGB color with text attributes
	boldOnBg := append(ui.Style{ui.Bold, ui.FgWhite}, ui.BgTrueColor(0xC0392B)...)
	u.Style(boldOnBg).Printf("Bold white text on a red background")
}

// Predefined and generated styles can be combined with append.
func Example_appendStyles() {
	u := ui.New(0)

	boldRed := append(ui.Style{ui.Bold}, ui.Red...)
	u.Style(boldRed).Printf("Bold red text")

	pinkOnGray := append(ui.FgTrueColor(0xFF0054), ui.Bg256Color(236)...)
	u.Style(pinkOnGray).Printf("True-color foreground on a 256-color background")

	fancy := append(ui.Style{ui.Bold, ui.Italic, ui.BgBlack}, ui.FgTrueColor(0x00AAFF)...)
	u.Style(fancy).Printf("Bold italic blue on black")
}

// Combined styles can be declared once and reused across the application.
func Example_reusableStyles() {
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
}

// V selects the verbosity of a message, and Style selects its style.
// Both return a new UI, so they can be chained in any order.
func Example_verbosityAndStyle() {
	u := ui.New(1)

	u.Printf("Hello, %s!", "World")                          // printed
	u.V(1).Printf("Resolving %d dependencies", 42)           // printed
	u.V(2).Printf("Cache hit: %s", "go.sum")                 // not printed
	u.Style(ui.Green).Printf("Build succeeded")              // printed in green
	u.V(1).Style(ui.Yellow).Printf("Retrying in %ds", 5)     // printed in yellow
	u.Style(ui.Red).V(3).Printf("Raw response: %s", "{...}") // not printed
}
