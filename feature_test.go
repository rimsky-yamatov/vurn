package main

import "testing"

func TestStringBuiltins(t *testing.T) {
	check(t, "[\" Ab \" \"cd\"] .trim .upper", "[AB CD]")
	check(t, "\"a-b\" .replace(\"-\", \"+\")", "a+b")
	check(t, "[\"ab\" \"cb\"] ?starts(\"a\")", "[ab]")
}

func TestNumberBuiltins(t *testing.T) {
	check(t, "[1.4 -1.6] .round; max([1 5], 3); pow(2, 10)", "[1 -2]\n[3 5]\n1024.0")
	check(t, "(rand(5, 1) == rand(5, 1)) !and", "true")
}
