package askit

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type errorWriter struct{}

func (errorWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestNewTerminalAsker(t *testing.T) {
	a := NewTerminalAsker()
	assert.NotNil(t, a)

	aa, ok := a.(*asker)
	assert.True(t, ok)
	assert.NotNil(t, aa.in)
	assert.Same(t, os.Stdout, aa.out)
	assert.NotNil(t, aa.notify)
	assert.NotNil(t, aa.disableEcho)
}

func TestAsker_Output(t *testing.T) {
	tests := []struct {
		name           string
		message        string
		expectedOutput string
	}{
		{
			name:           "OK",
			message:        "Hello, World!",
			expectedOutput: "Hello, World!\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			a := newAsker(strings.NewReader(""), buf)

			a.Output(tc.message)

			assert.Equal(t, tc.expectedOutput, buf.String())
		})
	}
}

func TestAsker_Ask(t *testing.T) {
	tests := []struct {
		name           string
		ctx            context.Context
		prompt         string
		input          string
		expectedOutput string
		expectedAnswer string
		expectedError  string
	}{
		{
			name:           "Success",
			ctx:            context.Background(),
			prompt:         "Enter name:",
			input:          "Nietzsche\n",
			expectedOutput: "Enter name: ",
			expectedAnswer: "Nietzsche",
		},
		{
			name:           "CRLF",
			ctx:            context.Background(),
			prompt:         "Enter name:",
			input:          "Nietzsche\r\n",
			expectedOutput: "Enter name: ",
			expectedAnswer: "Nietzsche",
		},
		{
			name:           "NoNewline",
			ctx:            context.Background(),
			prompt:         "Enter name:",
			input:          "Nietzsche",
			expectedOutput: "Enter name: ",
			expectedAnswer: "Nietzsche",
		},
		{
			name:          "EOF",
			ctx:           context.Background(),
			prompt:        "Enter name:",
			input:         "",
			expectedError: "EOF",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			a := newAsker(strings.NewReader(tc.input), buf)

			ans, err := a.Ask(tc.ctx, tc.prompt)

			if tc.expectedError != "" {
				assert.Empty(t, ans)
				assert.EqualError(t, err, tc.expectedError)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedAnswer, ans)
				assert.Equal(t, tc.expectedOutput, buf.String())
			}
		})
	}
}

func TestAsker_AskSecret(t *testing.T) {
	tests := []struct {
		name           string
		ctx            context.Context
		prompt         string
		input          string
		expectedOutput string
		expectedAnswer string
		expectedError  string
	}{
		{
			name:           "Success",
			ctx:            context.Background(),
			prompt:         "Enter password:",
			input:          "1234\n",
			expectedOutput: "Enter password: ",
			expectedAnswer: "1234",
		},
		{
			name:          "EOF",
			ctx:           context.Background(),
			prompt:        "Enter password:",
			input:         "",
			expectedError: "EOF",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			a := newAsker(strings.NewReader(tc.input), buf)

			ans, err := a.AskSecret(tc.ctx, tc.prompt)

			if tc.expectedError != "" {
				assert.Empty(t, ans)
				assert.EqualError(t, err, tc.expectedError)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedAnswer, ans)
				assert.Equal(t, tc.expectedOutput, buf.String())
			}
		})
	}
}

func TestAsker(t *testing.T) {
	t.Run("PipedInput", func(t *testing.T) {
		// Input from a file is not a terminal, so AskSecret reads it as is.
		f, err := os.CreateTemp(t.TempDir(), "input")
		assert.NoError(t, err)

		defer func() {
			_ = f.Close()
		}()

		_, err = f.WriteString("y\nalice\nsecret\n")
		assert.NoError(t, err)

		_, err = f.Seek(0, io.SeekStart)
		assert.NoError(t, err)

		buf := new(bytes.Buffer)
		a := newAsker(f, buf)

		ans, err := a.Ask(context.Background(), "Continue?")
		assert.NoError(t, err)
		assert.Equal(t, "y", ans)

		ans, err = a.Ask(context.Background(), "Username:")
		assert.NoError(t, err)
		assert.Equal(t, "alice", ans)

		ans, err = a.AskSecret(context.Background(), "Password:")
		assert.NoError(t, err)
		assert.Equal(t, "secret", ans)

		_, err = a.Ask(context.Background(), "More?")
		assert.Equal(t, io.EOF, err)

		assert.Equal(t, "Continue? Username: Password: More? ", buf.String())
	})

	t.Run("WriteFails", func(t *testing.T) {
		a := newAsker(strings.NewReader("Alice\n"), errorWriter{})

		ans, err := a.Ask(context.Background(), "Name:")
		assert.EqualError(t, err, "write failed")
		assert.Empty(t, ans)
	})

	t.Run("EchoDisabled", func(t *testing.T) {
		buf := new(bytes.Buffer)
		a := newAsker(strings.NewReader("secret\n"), buf)

		// Pretend the input is a terminal, and record whether it is restored.
		restored := false
		a.disableEcho = func() (func() error, error) {
			return func() error {
				restored = true
				return nil
			}, nil
		}

		ans, err := a.AskSecret(context.Background(), "Password:")
		assert.NoError(t, err)
		assert.Equal(t, "secret", ans)
		assert.Equal(t, "Password: \n", buf.String())
		assert.True(t, restored)
	})

	t.Run("Interrupted", func(t *testing.T) {
		// A pipe blocks the read until something is written, so the prompt waits for input.
		r, w := io.Pipe()
		defer r.Close() //nolint:errcheck
		defer w.Close() //nolint:errcheck

		buf := new(bytes.Buffer)
		a := newAsker(r, buf)

		// Send an interrupt as soon as the prompt starts listening for signals.
		a.notify = func(c chan<- os.Signal, _ ...os.Signal) {
			c <- os.Interrupt
		}

		ans, err := a.Ask(context.Background(), "Name:")
		assert.EqualError(t, err, "interrupted")
		assert.Empty(t, ans)
		assert.Equal(t, "Name: \n", buf.String())

		// Stop sending interrupts, so the next prompt waits for input.
		a.notify = func(chan<- os.Signal, ...os.Signal) {}

		// Write in a goroutine: a pipe write blocks until the asker reads the whole line, up to the newline.
		go func() {
			_, _ = io.WriteString(w, "alice\n")
		}()

		// The next prompt receives the line from the read left pending by the interrupted prompt.
		ans, err = a.Ask(context.Background(), "Username:")
		assert.NoError(t, err)
		assert.Equal(t, "alice", ans)
		assert.Equal(t, "Name: \nUsername: ", buf.String())
	})

	t.Run("ContextTimedOut", func(t *testing.T) {
		r, w := io.Pipe()
		defer r.Close() //nolint:errcheck
		defer w.Close() //nolint:errcheck

		buf := new(bytes.Buffer)
		a := newAsker(r, buf)

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		ans, err := a.Ask(ctx, "Name:")
		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Empty(t, ans)
		assert.Equal(t, "Name: \n", buf.String())
	})

	t.Run("ContextAlreadyDone", func(t *testing.T) {
		buf := new(bytes.Buffer)
		a := newAsker(strings.NewReader("alice\n"), buf)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		ans, err := a.Ask(ctx, "Name:")
		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, ans)
		assert.Empty(t, buf.String())
		assert.Nil(t, a.pending)
	})

	t.Run("ContextDoneWhileReading", func(t *testing.T) {
		// A pipe blocks the read until something is written, so the prompt waits for input.
		r, w := io.Pipe()
		defer r.Close() //nolint:errcheck
		defer w.Close() //nolint:errcheck

		buf := new(bytes.Buffer)
		a := newAsker(r, buf)

		// Cancel the context as soon as the prompt starts waiting.
		ctx, cancel := context.WithCancel(context.Background())
		a.notify = func(chan<- os.Signal, ...os.Signal) {
			cancel()
		}

		ans, err := a.Ask(ctx, "Name:")
		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, ans)
		assert.Equal(t, "Name: \n", buf.String())
	})

	t.Run("ContextDoneWhileReadingSecret", func(t *testing.T) {
		r, w := io.Pipe()
		defer r.Close() //nolint:errcheck
		defer w.Close() //nolint:errcheck

		buf := new(bytes.Buffer)
		a := newAsker(r, buf)

		// Pretend the input is a terminal, and record whether it is restored.
		restored := false
		a.disableEcho = func() (func() error, error) {
			return func() error {
				restored = true
				return nil
			}, nil
		}

		// Cancel the context as soon as the prompt starts waiting.
		ctx, cancel := context.WithCancel(context.Background())
		a.notify = func(chan<- os.Signal, ...os.Signal) {
			cancel()
		}

		ans, err := a.AskSecret(ctx, "Password:")
		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, ans)
		assert.Equal(t, "Password: \n", buf.String())
		assert.True(t, restored)
	})
}

func TestDisableEcho(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		// Open the controlling terminal directly instead of using os.Stdin
		// go test runs the test binary with stdin set to /dev/null or a pipe, not a TTY.
		tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
		if err != nil {
			t.Skipf("skipping: no controlling terminal: %v", err)
		}

		defer func() {
			_ = tty.Close()
		}()

		restore, err := disableEcho(tty.Fd())
		assert.NoError(t, err)
		assert.NotNil(t, restore)

		err = restore()
		assert.NoError(t, err)
	})

	t.Run("NotTerminal", func(t *testing.T) {
		r, w, err := os.Pipe()
		assert.NoError(t, err)

		defer func() {
			_ = r.Close()
			_ = w.Close()
		}()

		restore, err := disableEcho(r.Fd())
		assert.Error(t, err)
		assert.Nil(t, restore)
	})
}
