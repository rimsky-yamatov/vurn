package main

import (
	"strings"
	"testing"
)

func TestStringBuiltins(t *testing.T) {
	check(t, "[\" Ab \" \"cd\"] .trim .upper", "[AB CD]")
	check(t, "\"a-b\" .replace(\"-\", \"+\")", "a+b")
	check(t, "[\"ab\" \"cb\"] ?starts(\"a\")", "[ab]")
}

func TestNumberBuiltins(t *testing.T) {
	check(t, "[1.4 -1.6] .round; max([1 5], 3); pow(2, 10)", "[1 -2]\n[3 5]\n1024.0")
	check(t, "(rand(5, 1) == rand(5, 1)) !and", "true")
}

func TestOrder(t *testing.T) {
	check(t, "order([30 10 20]); sortby([\"c\" \"a\" \"b\"], [3 1 2])", "[1 2 0]\n[a b c]")
	check(t, "pick([1 2 3], [1 2 3] > 1); find([5 6], 6)", "[2 3]\n1")
}

func TestGroups(t *testing.T) {
	src := "k = [\"a\" \"b\" \"a\"]\nv = [1 2 5]\nuniq(k); countby(k); sumby(v, k); maxby(v, k); meanby(v, k)"
	check(t, src, "[a b]\n[2 1]\n[6 2]\n[5 2]\n[3.0 2.0]")
}

func TestUse(t *testing.T) {
	check(t, "use \"testdata/lib.vurn\"\nuse \"testdata/lib.vurn\"\ndouble(4)", "8")
}

func TestSeq(t *testing.T) {
	check(t, "seq(3, 1, -1); seq(0, 10, 5); seq(1, 0, 1)", "[3 2 1]\n[0 5 10]\n[]")
}

func TestFmt(t *testing.T) {
	check(t, "fmt([1 2.5], 2)", "[1.00 2.50]")
}

func TestSuggest(t *testing.T) {
	_, err := evalString("total = 1\ntotl")
	if err == nil || !strings.Contains(err.Error(), "did you mean total?") {
		t.Fatal(err)
	}
}
