package main

import (
	"bufio"
	"strings"
	"testing"
)

func runWithInput(t *testing.T, src, input string) string {
	t.Helper()
	env := newEnv()
	var out strings.Builder
	env.rt.in = bufio.NewReader(strings.NewReader(input))
	env.rt.out = &out
	if err := run(env, src, nil); err != nil {
		t.Fatalf("%q: %v", src, err)
	}
	return out.String()
}

func TestIO(t *testing.T) {
	cases := []struct{ src, in, want string }{
		{"in ints !+ -> out", "3 1 4\n", "8\n"},
		{"n = in int\n1..n -> out", "3\n", "1\n2\n3\n"},
		{"in lines ?has(\"E\") -> out", "ok\nE1\n", "E1\n"},
		{"[[1 2] [3 4]] -> out", "", "1 2\n3 4\n"},
	}
	for _, c := range cases {
		if got := runWithInput(t, c.src, c.in); got != c.want {
			t.Errorf("%q = %q, want %q", c.src, got, c.want)
		}
	}
}
