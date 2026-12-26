package main

import (
	"fmt"
	"slices"
	"strings"
)

// command handles a REPL line starting with ":" and reports whether to quit.
func command(env *Env, line string) bool {
	out := env.rt.out
	switch line {
	case ":quit", ":q":
		return true
	case ":vars":
		for _, name := range sortedKeys(env.vars) {
			fmt.Fprintf(out, "%s = %s\n", name, format(env.vars[name]))
		}
	case ":funcs":
		for _, name := range sortedKeys(env.rt.funcs) {
			fmt.Fprintf(out, "%s(%s)\n", name, strings.Join(env.rt.funcs[name].Params, ", "))
		}
	case ":builtins":
		fmt.Fprintln(out, strings.Join(sortedKeys(builtins), " "))
	default:
		fmt.Fprintln(out, ":vars  :funcs  :builtins  :quit")
	}
	return false
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
