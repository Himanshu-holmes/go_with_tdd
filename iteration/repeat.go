package iteration

import "strings"

func Repeat(char string, loop int) string {
	var repeated strings.Builder
	for i := 0; i < loop; i++ {
		repeated.WriteString(char)
	}
	return repeated.String()
}