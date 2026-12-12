package askit

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"

	"github.com/bgentry/speakeasy"
	"github.com/mattn/go-isatty"
)

// Asker is the interface for showing messages to the user and reading the user's input.
// [Ask] uses an Asker to interact with the user.
type Asker interface {
	// Output shows a message to the user, followed by a newline.
	Output(message string)

	// Ask shows a prompt to the user and returns the line of input entered, without the trailing newline.
	Ask(prompt string) (string, error)

	// AskSecret is like Ask, but the input is not echoed back to the user.
	// Use it for sensitive input such as passwords and tokens.
	AskSecret(prompt string) (string, error)
}

// NewTerminalAsker returns an Asker that reads from the standard input and writes to the standard output.
// It is safe for concurrent use by multiple goroutines.
//
// If the user sends an interrupt signal (e.g. Ctrl+C) while being asked, Ask and AskSecret return an error.
func NewTerminalAsker() Asker {
	return newAsker(os.Stdin, os.Stdout)
}

// asker implements the Asker interface.
type asker struct {
	sync.Mutex

	in  io.ReadCloser
	out io.WriteCloser
}

// newAsker creates an asker that reads input from in and writes output to out.
func newAsker(in io.ReadCloser, out io.WriteCloser) *asker {
	return &asker{
		in:  in,
		out: out,
	}
}

func (a *asker) Output(message string) {
	a.Lock()
	defer a.Unlock()

	_, _ = fmt.Fprintln(a.out, message)
}

func (a *asker) Ask(prompt string) (string, error) {
	return a.ask(prompt, false)
}

func (a *asker) AskSecret(prompt string) (string, error) {
	return a.ask(prompt, true)
}

func (a *asker) ask(prompt string, secret bool) (string, error) {
	a.Lock()
	defer a.Unlock()

	if _, err := fmt.Fprint(a.out, prompt+" "); err != nil {
		return "", err
	}

	// Listen for OS interrupt signals (e.g. Ctrl+C) so we can abort and return an error.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	defer signal.Stop(sigCh)

	errCh := make(chan error, 1)
	lineCh := make(chan string, 1)

	// Read user input in a goroutine to avoid blocking the signal handling.
	go func() {
		var line string
		var err error

		if secret && isatty.IsTerminal(os.Stdin.Fd()) {
			line, err = speakeasy.Ask("")
		} else {
			r := bufio.NewReader(a.in)
			line, err = r.ReadString('\n')
		}

		if err != nil {
			errCh <- err
			return
		}

		lineCh <- strings.TrimRight(line, "\r\n")
	}()

	select {
	case err := <-errCh:
		return "", err
	case line := <-lineCh:
		return line, nil
	case <-sigCh:
		_, _ = fmt.Fprintln(a.out)
		return "", errors.New("interrupted")
	}
}
