//go:build !darwin

package utils

import (
	"fmt"
	"os"
)

func clipboard(s string) {
	// no-op for non-darwin systems
	_ = s
	fmt.Fprintln(os.Stderr, "result not copied")
}
