package utils

import (
	"fmt"
)

func Output(v ...any) {
	s := fmt.Sprint(v...)
	copy(s)
	fmt.Println(s)
}

func Outputf(format string, v ...any) {
	s := fmt.Sprintf(format, v...)
	copy(s)
	fmt.Println(s)
}
