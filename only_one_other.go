//go:build !unix

package utils

import (
	"errors"
	"fmt"
)

func lockPidFile(name, path string) (func(), error) {
	return nil, fmt.Errorf("OnlyOne(%q): %w", name, errors.ErrUnsupported)
}
