package askit

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
)

// Asker is the interface for showing messages to the user and reading the user's input.
// [Ask] uses an Asker to interact with the user.
type Asker interface {
	// Output shows a message to the user, followed by a newline.
	Output(message string)

	// Ask shows a prompt to the user and returns the line of input entered, without the trailing newline.
	// If ctx is done before the user enters a line, Ask stops waiting and returns ctx.Err().
	Ask(ctx context.Context, prompt string) (string, error)

	// AskSecret is like Ask, but the input is not echoed back to the user.
	// Use it for sensitive input such as passwords and tokens.
	AskSecret(ctx context.Context, prompt string) (string, error)
}

// NewTerminalAsker returns an Asker that reads from the standard input and writes to the standard output.
// It is safe for concurrent use by multiple goroutines.
//
// AskSecret hides the input only when the standard input is a terminal on Linux, macOS, the BSDs, or Windows.
// Otherwise, such as when the input is piped, it reads the input as is.
//
// If the user sends an interrupt signal (e.g. Ctrl+C) while being asked, Ask and AskSecret return an error.
// If the context is done while being asked, they return the context error.
// In both cases, the terminal is restored, and a line the user enters afterwards goes to the next prompt.
func NewTerminalAsker() Asker {
	return newAsker(os.Stdin, os.Stdout)
}

type (
	// asker implements the Asker interface.
	asker struct {
		sync.Mutex

		// pending receives the result of a read that is still in progress.
		// It is set when a prompt is interrupted before the user enters a line,
		// so the next prompt receives that line instead of starting a competing read.
		pending chan readResult

		in  *bufio.Reader
		out io.Writer

		// notify registers a channel for receiving signals.
		// Tests replace it with a stub that sends signals directly, without a real interrupt.
		notify func(c chan<- os.Signal, sig ...os.Signal)

		// disableEcho stops the input from being echoed, if it is a terminal.
		// It returns a function that restores the terminal to its previous state.
		disableEcho func() (func() error, error)
	}

	// readResult is the outcome of reading one line of input.
	readResult struct {
		line string
		err  error
	}
)

// newAsker creates an asker that reads input from in and writes output to out.
func newAsker(in io.Reader, out io.Writer) *asker {
	a := &asker{
		in:     bufio.NewReader(in),
		out:    out,
		notify: signal.Notify,
	}

	// The input can only be a terminal if it has a file descriptor.
	// It is looked up here, since the buffered reader does not expose it.
	if f, ok := in.(interface{ Fd() uintptr }); ok {
		fd := f.Fd()
		a.disableEcho = func() (func() error, error) {
			return disableEcho(fd)
		}
	} else {
		a.disableEcho = func() (func() error, error) {
			return nil, errors.New("input is not a file")
		}
	}

	return a
}

func (a *asker) Output(message string) {
	a.Lock()
	defer a.Unlock()

	_, _ = fmt.Fprintln(a.out, message)
}

func (a *asker) Ask(ctx context.Context, prompt string) (string, error) {
	return a.ask(ctx, prompt, false)
}

func (a *asker) AskSecret(ctx context.Context, prompt string) (string, error) {
	return a.ask(ctx, prompt, true)
}

func (a *asker) ask(ctx context.Context, prompt string, secret bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	a.Lock()
	defer a.Unlock()

	if _, err := fmt.Fprint(a.out, prompt+" "); err != nil {
		return "", err
	}

	// For a secret, turn off echo while the user types, and restore it on return.
	// disabled records whether echo was actually turned off.
	disabled := false
	if secret {
		if restore, err := a.disableEcho(); err == nil {
			disabled = true
			defer func() { _ = restore() }()
		}
	}

	// Listen for OS interrupt signals (e.g. Ctrl+C) so we can abort and return an error.
	sigCh := make(chan os.Signal, 1)
	a.notify(sigCh, os.Interrupt)
	defer signal.Stop(sigCh)

	select {
	case res := <-a.readLine():
		a.pending = nil

		// The newline entered by the user is not echoed, we write one after the input.
		if disabled {
			_, _ = fmt.Fprintln(a.out)
		}

		return res.line, res.err

	case <-sigCh:
		// The read is left pending, and the next prompt receives its result.
		// End the prompt line, so the next output starts on a new line.
		_, _ = fmt.Fprintln(a.out)

		return "", errors.New("interrupted")

	case <-ctx.Done():
		// Same as an interrupt: the read is left pending, and the next prompt receives its result.
		// End the prompt line, so the next output starts on a new line.
		_, _ = fmt.Fprintln(a.out)

		return "", ctx.Err()
	}
}

// readLine returns a channel that receives the next line of input.
// It reads in a goroutine, so the caller can stop waiting when interrupted.
// If a previous read is still pending, it returns the channel of that read.
func (a *asker) readLine() <-chan readResult {
	if a.pending == nil {
		ch := make(chan readResult, 1)
		a.pending = ch

		go func() {
			line, err := a.in.ReadString('\n')

			// The last line of input may have no line terminator,
			// so EOF after some text still counts as a line.
			if errors.Is(err, io.EOF) && line != "" {
				err = nil
			}

			if err != nil {
				line = ""
			}

			ch <- readResult{
				line: strings.TrimRight(line, "\r\n"),
				err:  err,
			}
		}()
	}

	return a.pending
}
