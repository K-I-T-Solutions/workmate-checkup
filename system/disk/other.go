//go:build !linux && !windows
// +build !linux,!windows

package disk

import "errors"

func getDisks() ([]Info, error) {
	return nil, errors.New("disk listing not supported on this OS")
}
