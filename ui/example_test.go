package ui_test

import (
	"time"

	"github.com/neatplatform/craft/ui"
)

// A Style is a slice of ANSI codes, so a style literal can mix
// text attributes, foreground colors, and background colors.
func Example_styleLiteral() {
	u := ui.New(ui.Info)

	u.Infof(ui.Style{ui.Bold, ui.FgGreen}, "Build succeeded")
	u.Warnf(ui.Style{ui.Italic, ui.Underline, ui.FgYellow}, "Deprecated flag: %s", "--legacy")
	u.Errorf(ui.Style{ui.Bold, ui.FgWhite, ui.BgRed}, "Deploy failed: %s", "timeout")
}

// FgTrueColor and BgTrueColor create 24-bit RGB colors from hex values like 0xRRGGBB.
// They return a new Style on every call, so they can combine with append.
func Example_rgbColors() {
	u := ui.New(ui.Info)

	// Foreground RGB color
	u.Infof(ui.FgTrueColor(0xFF0054), "Now: %s", time.Now())

	// Background RGB color
	u.Infof(ui.BgTrueColor(0x1E3A8A), "Text on a dark blue background")

	// Foreground and background RGB colors combined
	fgOnBg := append(ui.FgTrueColor(0xFFD700), ui.BgTrueColor(0x2D2D2D)...)
	u.Infof(fgOnBg, "Gold text on a charcoal background")

	// Background RGB color with text attributes
	boldOnBg := append(ui.Style{ui.Bold, ui.FgWhite}, ui.BgTrueColor(0xC0392B)...)
	u.Warnf(boldOnBg, "Bold white text on a red background")
}

// Predefined and generated styles can be combined with append.
func Example_appendStyles() {
	u := ui.New(ui.Info)

	boldRed := append(ui.Style{ui.Bold}, ui.Red...)
	u.Infof(boldRed, "Bold red text")

	pinkOnGray := append(ui.FgTrueColor(0xFF0054), ui.Bg256Color(236)...)
	u.Infof(pinkOnGray, "True-color foreground on a 256-color background")

	fancy := append(ui.Style{ui.Bold, ui.Italic, ui.BgBlack}, ui.FgTrueColor(0x00AAFF)...)
	u.Infof(fancy, "Bold italic blue on black")
}

// Combined styles can be declared once and reused across the application.
func Example_reusableStyles() {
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
}
