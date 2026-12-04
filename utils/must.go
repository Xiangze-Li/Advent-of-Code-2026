package utils

import (
	"log"
	"runtime/debug"
)

func Must[T any](v T, err error) T {
	if err != nil {
		log.Fatalf("%v\n%s", err, debug.Stack())
	}
	return v
}
