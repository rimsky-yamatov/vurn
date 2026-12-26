package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var version = "0.3.0"

const usage = `usage:
  vurn               start the REPL
  vurn file.vurn     run a file
  vurn 'code'        run a one-liner
  vurn file.vurn a b   args() is [a b]

flags:
  --deterministic    add floats strictly left to right (no chunked sums)
  --threads=N        number of worker threads (default: CPU count)
  --version          print the version
  --help             show this help
`

func main() { os.Exit(cli(newEnv(), os.Args[1:])) }

func cli(env *Env, args []string) int {
	var rest []string
	for _, a := range args {
		if s, ok := strings.CutPrefix(a, "--threads="); ok {
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > 1024 {
				fmt.Fprintln(env.rt.errw, "vurn: --threads needs a number from 1 to 1024")
				return 2
			}
			env.rt.threads = n
			continue
		}
		switch a {
		case "--deterministic":
			env.rt.deterministic = true
		case "--version":
			fmt.Fprintln(env.rt.out, "vurn", version)
			return 0
		case "--help", "-h":
			fmt.Fprint(env.rt.out, usage)
			return 0
		default:
			rest = append(rest, a)
		}
	}
	if len(rest) == 0 {
		repl(env)
		return 0
	}
	for _, a := range rest[1:] {
		env.rt.args = append(env.rt.args, a)
	}
	src := rest[0]
	src0 := src
	if strings.HasSuffix(src, ".vurn") {
		b, err := os.ReadFile(src)
		if err != nil {
			fmt.Fprintln(env.rt.errw, "vurn:", err)
			return 1
		}
		src = string(b)
		env.rt.dir = filepath.Dir(src0)
	}
	if err := run(env, src, nil); err != nil {
		fmt.Fprintln(env.rt.errw, "vurn:", err)
		return 1
	}
	return 0
}
