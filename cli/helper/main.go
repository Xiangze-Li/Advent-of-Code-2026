package main

/*
Credit: https://github.com/alexchao26/advent-of-code-go/
*/

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/Xiangze-Li/Advent-of-Code-2026/utils"
)

//go:embed daily/daily.go
var daily []byte

func dirname() string {
	_, filename, _, ok := runtime.Caller(1)
	if !ok {
		log.Fatal("getting calling function")
	}
	return filepath.Dir(filename)
}

func writeToFile(filename string, contents []byte) {
	_ = utils.Must(0, os.MkdirAll(filepath.Dir(filename), os.ModePerm))
	if _, err := os.Stat(filename); err == nil {
		return
	}
	_ = utils.Must(0, os.WriteFile(filename, contents, os.FileMode(0644)))
}

func main() {
	day, year, cookie := parseFlags()

	base := filepath.Join(dirname(), "..", "..", fmt.Sprintf("d%02d", day))

	writeToFile(filepath.Join(base, "input.txt"), getInput(day, year, cookie))
	writeToFile(filepath.Join(base, "example.txt"), []byte{})
	writeToFile(filepath.Join(base, "main.go"), daily)
}
