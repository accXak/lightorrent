//go:build !windows

package internal

import "errors"

func windowsSleep() error {
	return errors.New("not supported on this OS")
}
