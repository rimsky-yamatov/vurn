package main

type Kind int

const (
	EOF Kind = iota
	NEWLINE
	INT
	FLOAT
	STRING
	IDENT
	OP
)

type Token struct {
	Kind  Kind
	Text  string
	Pos   Pos
	Space bool // preceded by whitespace
}

var keywords = map[string]bool{
	"and": true, "or": true, "not": true, "in": true, "out": true,
	"err": true, "last": true, "none": true, "true": true, "false": true,
}
