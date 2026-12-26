package main

import (
	"fmt"
	"io"
	"strings"
)

// repl reads lines and prints each result. A definition ending in "="
// continues until a blank line.
func repl(env *Env) {
	read := func(prompt string) (string, bool) {
		fmt.Fprint(env.rt.out, prompt)
		s, err := env.rt.in.ReadString('\n')
		return strings.TrimRight(s, "\r\n"), err == nil || (err == io.EOF && s != "")
	}
	for {
		src, ok := read("vurn> ")
		if !ok {
			fmt.Fprintln(env.rt.out)
			return
		}
		if strings.HasPrefix(strings.TrimSpace(src), ":") {
			if command(env, strings.TrimSpace(src)) {
				return
			}
			continue
		}
		if strings.HasSuffix(strings.TrimSpace(src), "=") {
			for {
				more, ok := read("  ... ")
				if !ok || strings.TrimSpace(more) == "" {
					break
				}
				src += "\n" + more
			}
		}
		err := run(env, src, func(v Value) {
			if v != nil {
				fmt.Fprintln(env.rt.out, format(v))
			}
		})
		if err != nil {
			fmt.Fprintln(env.rt.errw, "error:", err)
		}
	}
}
