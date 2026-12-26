package main

import "testing"

func TestWindowModes(t *testing.T) {
	check(t, "[1 2 3 4] !+[3 valid]", "[6 9]")
	check(t, "[1 3 5 7] !mean[2 valid]", "[2.0 4.0 6.0]")
	check(t, "[1 2] !+[5 valid]", "[]")
	check(t, "[1 5 2 4] !max[3]", "[5 5 5 4]")
}
