//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package askit

import "syscall"

const (
	ioctlGetTermios = syscall.TIOCGETA
	ioctlSetTermios = syscall.TIOCSETA
)
