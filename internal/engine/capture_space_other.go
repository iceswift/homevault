//go:build !linux

package engine

import "errors"

func captureFreeBytes(string) (uint64, error) {
	return 0, errors.New("fresh capture requires Linux")
}
