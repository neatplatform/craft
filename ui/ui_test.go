package ui

import (
	"bytes"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func newTestUI(level Level) (*ui, *bytes.Buffer) {
	buf := new(bytes.Buffer)
	u := &ui{
		shared: &shared{
			writer: buf,
			level:  level,
		},
	}

	return u, buf
}

func TestNew(t *testing.T) {
	tests := []struct {
		name  string
		level Level
	}{
		{
			name:  "Zero",
			level: 0,
		},
		{
			name:  "Two",
			level: 2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := New(tc.level)
			assert.NotNil(t, u)

			uu, ok := u.(*ui)
			assert.True(t, ok)
			assert.Equal(t, tc.level, uu.level)
			assert.NotNil(t, uu.writer)
			assert.Equal(t, Level(0), uu.v)
			assert.Nil(t, uu.style)
		})
	}
}

func TestUI_Level(t *testing.T) {
	tests := []struct {
		name  string
		level Level
	}{
		{
			name:  "Zero",
			level: 0,
		},
		{
			name:  "Two",
			level: 2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, _ := newTestUI(tc.level)

			assert.Equal(t, tc.level, u.Level())
			assert.Equal(t, tc.level, u.V(5).Style(Red).Level())
		})
	}
}

func TestUI_V(t *testing.T) {
	u, _ := newTestUI(0)
	styled := u.Style(Red)

	v := styled.V(2).(*ui)

	assert.Same(t, u.shared, v.shared)
	assert.Equal(t, Level(2), v.v)
	assert.Equal(t, Red, v.style)
	assert.Equal(t, Level(0), styled.(*ui).v)
}

func TestUI_Style(t *testing.T) {
	u, _ := newTestUI(0)
	verbose := u.V(2)

	s := verbose.Style(Red).(*ui)

	assert.Same(t, u.shared, s.shared)
	assert.Equal(t, Level(2), s.v)
	assert.Equal(t, Red, s.style)
	assert.Nil(t, verbose.(*ui).style)
}

func TestUI_Printf(t *testing.T) {
	tests := []struct {
		name           string
		level          Level
		v              Level
		style          Style
		format         string
		args           []any
		expectedOutput string
	}{
		{
			name:           "Plain",
			level:          0,
			v:              0,
			format:         "Hello, %s!",
			args:           []any{"World"},
			expectedOutput: "Hello, World!\n",
		},
		{
			name:           "Styled",
			level:          0,
			v:              0,
			style:          Blue,
			format:         "Hello, %s!",
			args:           []any{"World"},
			expectedOutput: "\x1b[34mHello, World!\x1b[0m\n",
		},
		{
			name:           "MixStyle",
			level:          0,
			v:              0,
			style:          Style{BgYellow, FgMagenta, Bold, BlinkSlow},
			format:         "Hello, %s!",
			args:           []any{"World"},
			expectedOutput: "\x1b[43;35;1;5mHello, World!\x1b[0m\n",
		},
		{
			name:           "VerbosityBelowLevel",
			level:          2,
			v:              1,
			format:         "Hello, %s!",
			args:           []any{"World"},
			expectedOutput: "Hello, World!\n",
		},
		{
			name:           "VerbosityAtLevel",
			level:          2,
			v:              2,
			style:          Green,
			format:         "Hello, %s!",
			args:           []any{"World"},
			expectedOutput: "\x1b[32mHello, World!\x1b[0m\n",
		},
		{
			name:           "VerbosityAboveLevel",
			level:          1,
			v:              2,
			format:         "Hello, %s!",
			args:           []any{"World"},
			expectedOutput: "",
		},
		{
			name:           "Silenced",
			level:          -1,
			v:              0,
			format:         "Hello, %s!",
			args:           []any{"World"},
			expectedOutput: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, buf := newTestUI(tc.level)

			u.V(tc.v).Style(tc.style).Printf(tc.format, tc.args...)

			assert.Equal(t, tc.expectedOutput, buf.String())
		})
	}
}

func TestUI_Concurrent(t *testing.T) {
	u, buf := newTestUI(1)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			u.V(Level(i%3)).Style(Green).Printf("%d", i)
		}(i)
	}
	wg.Wait()

	assert.NotEmpty(t, buf.String())
}
