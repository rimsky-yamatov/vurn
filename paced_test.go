package main

import (
	"strings"
	"testing"
	"time"
)

func TestEvery(t *testing.T) {
	env := newEnv()
	var out strings.Builder
	var waits []time.Duration
	env.rt.out = &out
	env.rt.sleep = func(d time.Duration) { waits = append(waits, d) }
	if err := run(env, "seq(3, 1, -1) -> out every 0.5", nil); err != nil {
		t.Fatal(err)
	}
	if out.String() != "3\n2\n1\n" || len(waits) != 2 || waits[0] != 500*time.Millisecond {
		t.Fatal(out.String(), waits)
	}
}
