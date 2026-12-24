package main

import (
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	env := newEnv()
	var out, errs strings.Builder
	env.rt.out, env.rt.errw = &out, &errs
	if code := cli(env, []string{"--version"}); code != 0 || out.String() != "vurn "+version+"\n" {
		t.Fatal(code, out.String())
	}
	if code := cli(env, []string{"1/0"}); code != 1 || !strings.Contains(errs.String(), "division by zero") {
		t.Fatal(code, errs.String())
	}
}
