package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExamples(t *testing.T) {
	files, err := filepath.Glob("examples/*.vurn")
	if err != nil || len(files) == 0 {
		t.Fatal("no examples", err)
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		base := strings.TrimSuffix(f, ".vurn")
		input, _ := os.ReadFile(base + ".in") // optional
		want, err := os.ReadFile(base + ".out")
		if err != nil {
			t.Fatal(err)
		}
		env := newEnv()
		var out strings.Builder
		env.rt.in = bufio.NewReader(strings.NewReader(string(input)))
		env.rt.out = &out
		env.rt.sleep = func(time.Duration) {} // no real waiting
		if err := run(env, string(src), nil); err != nil {
			t.Errorf("%s: %v", f, err)
		} else if out.String() != string(want) {
			t.Errorf("%s:\ngot:\n%swant:\n%s", f, out.String(), want)
		}
	}
}
