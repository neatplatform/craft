// Package ui provides a terminal interface for printing styled output
// with configurable verbosity in short-lived command-line applications.
//
// # Verbosity
//
// [UI.V] returns a UI that prints at a given verbosity.
// A message is printed only if its verbosity is less than or equal to the UI's level.
// The higher the verbosity of a message is, the lower is its priority.
//
// Messages printed without V have verbosity 0, and a negative level silences all output.
//
// # Styles
//
// [UI.Style] returns a UI that prints with a given [Style].
// A Style is a slice of [ANSICode] values that are applied together,
// so text attributes, foreground colors, and background colors can be combined in a single style:
//
//	title := ui.Style{ui.Bold, ui.Underline, ui.FgCyan}
//	u.Style(title).Printf("Release v%s", version)
//
// # Derived UIs
//
// V and Style can be chained in any order, and each call returns a new UI
// that keeps the settings of the UI it was derived from:
//
//	u.V(2).Style(subtitle).Printf("Hello, %s!", name)
//
// A derived UI can be stored and reused. All UIs derived from the same UI share its output,
// and they are safe to use concurrently from multiple goroutines.
package ui

import (
	"fmt"
	"io"
	"os"
	"sync"
)

// Level represents a verbosity level.
// The higher the verbosity of a message, the lower its priority.
// A message at verbosity v is printed only if v is less than or equal to the UI level.
type Level int

// UI is the interface for showing output messages to users in command-line applications.
//
// It is meant for short-lived command-line tools, not as a logger for long-running processes.
// Its level is set once with New and cannot be changed afterwards.
type UI interface {
	// Level returns the current verbosity level of the UI.
	Level() Level
	// V returns a UI that prints at the given verbosity.
	V(Level) UI
	// Style returns a UI that prints with the given style.
	Style(Style) UI
	// Printf prints a formatted message followed by a newline.
	Printf(string, ...any)
}

// ui implements the UI interface.
type ui struct {
	*shared

	v     Level
	style Style
}

// shared is the state shared by a UI and all UIs derived from it.
type shared struct {
	sync.Mutex

	writer io.Writer
	level  Level
}

// New creates a new UI instance that prints messages at verbosity 0 through level.
// This is a concurrent-safe UI and can be used across multiple Go routines.
func New(level Level) UI {
	return &ui{
		shared: &shared{
			writer: os.Stdout,
			level:  level,
		},
	}
}

func (u *ui) Level() Level {
	return u.level
}

func (u *ui) V(v Level) UI {
	return &ui{
		shared: u.shared,
		v:      v,
		style:  u.style,
	}
}

func (u *ui) Style(s Style) UI {
	return &ui{
		shared: u.shared,
		v:      u.v,
		style:  s,
	}
}

func (u *ui) Printf(format string, a ...any) {
	if u.v > u.level {
		return
	}

	var s string
	if len(u.style) > 0 {
		s = u.style.sprintf(format, a...)
	} else {
		s = fmt.Sprintf(format, a...)
	}

	u.Lock()
	defer u.Unlock()

	_, _ = fmt.Fprintln(u.writer, s)
}
