package main

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
		env := newEnv()
		env.rt.in = bufio.NewReader(strings.NewReader("1 2 3\n"))
		env.rt.out = io.Discard
		if strings.Contains(f, "grep") {
			env.rt.in = bufio.NewReader(strings.NewReader("ERROR x\n"))
		}
		if err := run(env, string(src), nil); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}
