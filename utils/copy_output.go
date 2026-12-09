package utils

import (
	"fmt"
)

func Output(v ...any) {
	s := fmt.Sprint(v...)
	clipboard(s)
	fmt.Println(s)
}

func Outputf(format string, v ...any) {
	s := fmt.Sprintf(format, v...)
	clipboard(s)
	fmt.Println(s)
}
