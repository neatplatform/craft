//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd || windows)

package askit

import "errors"

// disableEcho is not supported on this platform, so input is always echoed.
func disableEcho(uintptr) (func() error, error) {
	return nil, errors.New("disabling echo is not supported on this platform")
}
