package main

import "testing"

func TestLex(t *testing.T) {
	toks, err := lex("x ->> out # c\n1..3")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, k := range toks {
		got = append(got, k.Text)
	}
	want := []string{"x", "->>", "out", "\n", "1", "..", "3", ""}
	if len(got) != len(want) {
		t.Fatalf("got %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}
