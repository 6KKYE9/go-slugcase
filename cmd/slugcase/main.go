package main

import (
	"bufio"
	"fmt"
	"os"

	"slugcase"
)

func main() {
	style := "camel"
	if len(os.Args) > 1 {
		style = os.Args[1]
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		var out string
		switch style {
		case "pascal", "Pascal":
			out = slugcase.Pascal(line)
		case "snake", "Snake":
			out = slugcase.Snake(line)
		case "kebab", "Kebab":
			out = slugcase.Kebab(line)
		default:
			out = slugcase.Camel(line)
		}
		fmt.Println(out)
	}
}
