package main

import "testing"

func TestWindowModes(t *testing.T) {
	check(t, "[1 2 3 4] !+[3 valid]", "[6 9]")
	check(t, "[1 3 5 7] !mean[2 valid]", "[2.0 4.0 6.0]")
	check(t, "[1 2] !+[5 valid]", "[]")
	check(t, "[1 5 2 4] !max[3]", "[5 5 5 4]")
}

func TestShapeBuiltins(t *testing.T) {
	check(t, "window([1 2 3 4], 3)", "[[1 2 3] [2 3 4]]")
	check(t, "chunk([1 2 3], 2)", "[[1 2] [3 none]]")
	check(t, "reshape(1..6, [2 3]) .transpose", "[[1 4] [2 5] [3 6]]")
	check(t, "full(0, [2 2]) .flat", "[0 0 0 0]")
	check(t, "take([1 2 3], 2); drop([1 2 3], 2)", "[1 2]\n[3]")
}
