package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFg256Color(t *testing.T) {
	tests := []struct {
		name          string
		code          int
		expectedStyle Style
	}{
		{
			name:          "Negative",
			code:          -1,
			expectedStyle: Style{38, 5, 0},
		},
		{
			name:          "TooLarge",
			code:          256,
			expectedStyle: Style{38, 5, 0},
		},
		{
			name:          "Min",
			code:          0,
			expectedStyle: Style{38, 5, 0},
		},
		{
			name:          "Max",
			code:          255,
			expectedStyle: Style{38, 5, 255},
		},
		{
			name:          "Orange",
			code:          214,
			expectedStyle: Style{38, 5, 214},
		},
		{
			name:          "RedOrange",
			code:          202,
			expectedStyle: Style{38, 5, 202},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedStyle, Fg256Color(tc.code))
		})
	}
}

func TestBg256Color(t *testing.T) {
	tests := []struct {
		name          string
		code          int
		expectedStyle Style
	}{
		{
			name:          "Negative",
			code:          -1,
			expectedStyle: Style{48, 5, 7},
		},
		{
			name:          "TooLarge",
			code:          256,
			expectedStyle: Style{48, 5, 7},
		},
		{
			name:          "Min",
			code:          0,
			expectedStyle: Style{48, 5, 0},
		},
		{
			name:          "Max",
			code:          255,
			expectedStyle: Style{48, 5, 255},
		},
		{
			name:          "BrightGreen",
			code:          82,
			expectedStyle: Style{48, 5, 82},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedStyle, Bg256Color(tc.code))
		})
	}
}

func TestFgTrueColor(t *testing.T) {
	tests := []struct {
		name          string
		rgb           int
		expectedStyle Style
	}{
		{
			name:          "Negative",
			rgb:           -1,
			expectedStyle: Style{38, 2, 0, 0, 0},
		},
		{
			name:          "TooLarge",
			rgb:           0x1000000,
			expectedStyle: Style{38, 2, 0, 0, 0},
		},
		{
			name:          "Min",
			rgb:           0x000000,
			expectedStyle: Style{38, 2, 0, 0, 0},
		},
		{
			name:          "Max",
			rgb:           0xFFFFFF,
			expectedStyle: Style{38, 2, 255, 255, 255},
		},
		{
			name:          "OK",
			rgb:           0x8ECAE6,
			expectedStyle: Style{38, 2, 142, 202, 230},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedStyle, FgTrueColor(tc.rgb))
		})
	}
}

func TestBgTrueColor(t *testing.T) {
	tests := []struct {
		name          string
		rgb           int
		expectedStyle Style
	}{
		{
			name:          "Negative",
			rgb:           -1,
			expectedStyle: Style{48, 2, 255, 255, 255},
		},
		{
			name:          "TooLarge",
			rgb:           0x1000000,
			expectedStyle: Style{48, 2, 255, 255, 255},
		},
		{
			name:          "Min",
			rgb:           0x000000,
			expectedStyle: Style{48, 2, 0, 0, 0},
		},
		{
			name:          "Max",
			rgb:           0xFFFFFF,
			expectedStyle: Style{48, 2, 255, 255, 255},
		},
		{
			name:          "OK",
			rgb:           0x023047,
			expectedStyle: Style{48, 2, 2, 48, 71},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedStyle, BgTrueColor(tc.rgb))
		})
	}
}

func TestStyle_sprintf(t *testing.T) {
	tests := []struct {
		name           string
		s              Style
		format         string
		args           []any
		expectedString string
	}{
		{
			name:           "Empty",
			s:              Style{},
			format:         "Hello, %s!",
			args:           []any{"World"},
			expectedString: "\x1b[mHello, World!\x1b[0m",
		},
		{
			name:           "Bold",
			s:              Style{Bold},
			format:         "Hello, %s!",
			args:           []any{"World"},
			expectedString: "\x1b[1mHello, World!\x1b[0m",
		},
		{
			name:           "FgGreen",
			s:              Style{FgGreen},
			format:         "Hello, %s!",
			args:           []any{"World"},
			expectedString: "\x1b[32mHello, World!\x1b[0m",
		},
		{
			name:           "BgBlue",
			s:              Style{BgBlue},
			format:         "Hello, %s!",
			args:           []any{"World"},
			expectedString: "\x1b[44mHello, World!\x1b[0m",
		},
		{
			name:           "MixStyle",
			s:              Style{BgYellow, FgMagenta, Bold, BlinkSlow},
			format:         "Hello, %s!",
			args:           []any{"World"},
			expectedString: "\x1b[43;35;1;5mHello, World!\x1b[0m",
		},
		{
			name:           "Fg256Color",
			s:              Fg256Color(214),
			format:         "%d items",
			args:           []any{3},
			expectedString: "\x1b[38;5;214m3 items\x1b[0m",
		},
		{
			name:           "BgTrueColor",
			s:              BgTrueColor(0x023047),
			format:         "plain",
			args:           nil,
			expectedString: "\x1b[48;2;2;48;71mplain\x1b[0m",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.s.sprintf(tc.format, tc.args...)

			assert.Equal(t, tc.expectedString, s)
		})
	}
}
