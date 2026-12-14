//go:build windows

package askit

import "syscall"

// Console mode flags (see https://learn.microsoft.com/en-us/windows/console/setconsolemode).
const (
	enableProcessedInput = 0x0001
	enableLineInput      = 0x0002
	enableEchoInput      = 0x0004
)

var procSetConsoleMode = syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")

// disableEcho turns off echoing of input on the console referred to by fd.
// It returns a function that restores the console to its previous mode.
// It returns an error if fd does not refer to a console.
func disableEcho(fd uintptr) (func() error, error) {
	h := syscall.Handle(fd)

	var old uint32
	if err := syscall.GetConsoleMode(h, &old); err != nil {
		return nil, err
	}

	// Keep reading line by line, and keep Ctrl+C generating an interrupt signal.
	mode := old&^enableEchoInput | enableLineInput | enableProcessedInput
	if err := setConsoleMode(h, mode); err != nil {
		return nil, err
	}

	return func() error {
		return setConsoleMode(h, old)
	}, nil
}

func setConsoleMode(h syscall.Handle, mode uint32) error {
	if r, _, err := procSetConsoleMode.Call(uintptr(h), uintptr(mode)); r == 0 {
		return err
	}

	return nil
}
