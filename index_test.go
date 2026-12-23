package main

import "testing"

func TestIndex(t *testing.T) {
	check(t, "x = 10..14\nx[0]; x[last]; x[1..2]", "10\n14\n[11 12]")
	check(t, "x = [1 2 3]\nx[-1] | 0; x[+1] | 0", "[0 1 2]\n[2 3 0]")
	check(t, "x = [3 6 9]\n(x[-1] + x + x[+1]) / 3 | x", "[3 6.0 9]")
	check(t, "g = [[1 2] [3 4]]\ng[1, 0]", "3")
}

func TestMatmul(t *testing.T) {
	check(t, "a = [[1 2] [3 4]]\nb = [[5 6] [7 8]]\na{i k} * b{k j} !+{k}", "[[19 22] [43 50]]")
}

func TestLife(t *testing.T) {
	src := `life(g) =
    n = g !+[3x3] - g
    n == 3 or g and n == 2
g = [[0 0 0] [1 1 1] [0 0 0]] == 1
g .life
g ^2 life
[1 1 1] !+[3 wrap]`
	check(t, src, "[[false true false] [false true false] [false true false]]\n"+
		"[[false false false] [true true true] [false false false]]\n[3 3 3]")
}
