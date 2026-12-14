//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package askit

import (
	"syscall"
	"unsafe"
)

// disableEcho turns off echoing of input on the terminal referred to by fd.
// It returns a function that restores the terminal to its previous state.
// It returns an error if fd does not refer to a terminal.
func disableEcho(fd uintptr) (func() error, error) {
	var old syscall.Termios
	if err := ioctlTermios(fd, ioctlGetTermios, &old); err != nil {
		return nil, err
	}

	t := old
	t.Lflag &^= syscall.ECHO
	// Keep reading line by line, and keep Ctrl+C generating an interrupt signal.
	t.Lflag |= syscall.ICANON | syscall.ISIG
	t.Iflag |= syscall.ICRNL

	if err := ioctlTermios(fd, ioctlSetTermios, &t); err != nil {
		return nil, err
	}

	return func() error {
		return ioctlTermios(fd, ioctlSetTermios, &old)
	}, nil
}

func ioctlTermios(fd, req uintptr, t *syscall.Termios) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(unsafe.Pointer(t)))
	if errno != 0 {
		return errno
	}

	return nil
}
