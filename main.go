package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: vurn <file.vurn | code>")
		os.Exit(2)
	}
	src := os.Args[1]
	if strings.HasSuffix(src, ".vurn") {
		b, err := os.ReadFile(src)
		if err != nil {
			fmt.Fprintln(os.Stderr, "vurn:", err)
			os.Exit(1)
		}
		src = string(b)
	}
	if err := run(newEnv(), src, nil); err != nil {
		fmt.Fprintln(os.Stderr, "vurn:", err)
		os.Exit(1)
	}
}
