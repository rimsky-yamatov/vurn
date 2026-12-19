package main

import (
	"strings"
	"testing"
)

// evalString returns the printed form of every expression result.
func evalString(src string) (string, error) {
	var out []string
	err := run(newEnv(), src, func(v Value) { out = append(out, format(v)) })
	return strings.Join(out, "\n"), err
}

func check(t *testing.T, src, want string) {
	t.Helper()
	got, err := evalString(src)
	if err != nil {
		t.Errorf("%q: %v", src, err)
	} else if got != want {
		t.Errorf("%q = %q, want %q", src, got, want)
	}
}

func TestExpressions(t *testing.T) {
	check(t, "1 + 2 * 3", "7")
	check(t, "7 / 2; 7 // 2; -7 // 2", "3.5\n3\n-4")
	check(t, "[1 -2 3] * 2", "[2 -4 6]")
	check(t, "x = 1..5\n(x %% 2: x) | 0", "[0 2 0 4 0]")
	check(t, "n = 1..5\n(n%%3: \"Fizz\") + (n%%5: \"Buzz\") | n", "[1 2 Fizz 4 Buzz]")
}

func TestFunctions(t *testing.T) {
	check(t, "fact(n) = (n <= 1: 1) | n * fact(n - 1)\nfact(5)", "120")
	check(t, "f(x) =\n    y = x * 2\n    y + 1\nf(3)", "7")
}

func TestErrors(t *testing.T) {
	for _, src := range []string{"1/0", "[1 2] + [1 2 3]", "x", "9223372036854775807 + 1", "\"a\" + 1"} {
		if _, err := evalString(src); err == nil {
			t.Errorf("%q: expected error", src)
		}
	}
}

func TestReduceAndFilter(t *testing.T) {
	check(t, "x = 1..10\nx !+; x !max; x !*", "55\n10\n3628800")
	check(t, "[3 -1 4] ?(>0) *2 !+", "14")
	check(t, "[[1 2] [3 4]] !+{0}", "[4 6]")
}

func TestScan(t *testing.T) {
	check(t, "[1 2 3] >>+", "[1 3 6]")
	check(t, "[1 2 3] <<+", "[6 5 3]")
	check(t, "[1 5 2] >>max", "[1 5 5]")
	check(t, "[[1 2] [3 4]] >>+{0}", "[[1 2] [4 6]]")
}

func TestRewrite(t *testing.T) {
	check(t, "[5 2 4 1 3] ~(a>b: b a)", "[1 2 3 4 5]")
	check(t, "double(x) = (x < 100: x * 2) | x\n1 ~double", "128")
	check(t, "1 ^10 (*2)", "1024")
}

func TestBuiltins(t *testing.T) {
	check(t, "[3 1 3 2] .sort .uniq", "[1 2 3]")
	check(t, "[\"ab\" \"cd\"] ?has(\"c\")", "[cd]")
	check(t, "\"a,b\" .split(\",\") .join(\"-\")", "a-b")
	check(t, "1..6 ?even", "[2 4 6]")
}
