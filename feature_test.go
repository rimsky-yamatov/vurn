package main

import "testing"

func TestStringBuiltins(t *testing.T) {
	check(t, "[\" Ab \" \"cd\"] .trim .upper", "[AB CD]")
	check(t, "\"a-b\" .replace(\"-\", \"+\")", "a+b")
	check(t, "[\"ab\" \"cb\"] ?starts(\"a\")", "[ab]")
}
