//go:build !linux && !windows
// +build !linux,!windows

package ram

import "errors"

func GetRAMInfo() (int, int, error) {
	return 0, 0, errors.New("RAM check not supported on this OS")
}
