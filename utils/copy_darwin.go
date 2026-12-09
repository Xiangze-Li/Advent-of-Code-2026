//go:build darwin

package utils

import (
	"log"
	"os/exec"
	"strings"
)

func clipboard(s string) {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(s)
	if err := cmd.Run(); err != nil {
		log.Printf("copy output to clipboard: %v", err)
	}
}
