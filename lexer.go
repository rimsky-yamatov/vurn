package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// operators, longest first.
var operators = []string{
	"->>", "->", ">>", "<<", "==", "!=", "<=", ">=", "//", "%%", "..",
	"+", "-", "*", "/", "%", "<", ">", "=", "!", "?", "~", "^", ".",
	"|", "&", ":", ",", "(", ")", "[", "]", "{", "}", ";",
}

// a newline after one of these does not end the statement.
var continues = map[string]bool{
	"+": true, "-": true, "*": true, "/": true, "//": true, "%": true, "%%": true,
	"==": true, "!=": true, "<": true, ">": true, "<=": true, ">=": true,
	"|": true, ":": true, ",": true, "and": true, "or": true,
}

func lex(src string) ([]Token, error) {
	var toks []Token
	line, col, depth, space := 1, 1, 0, false
	i := 0
	emit := func(k Kind, text string, n int) {
		toks = append(toks, Token{k, text, Pos{line, col}, space})
		col += utf8.RuneCountInString(src[i : i+n])
		i += n
		space = false
	}
	for i < len(src) {
		r, w := utf8.DecodeRuneInString(src[i:])
		switch {
		case r == '#':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case r == '\n':
			last := ""
			if len(toks) > 0 {
				last = toks[len(toks)-1].Text
			}
			if depth == 0 && !continues[last] && last != "" && last != "\n" {
				toks = append(toks, Token{NEWLINE, "\n", Pos{line, col}, space})
			}
			i++
			line, col, space = line+1, 1, true
		case unicode.IsSpace(r):
			i += w
			col++
			space = true
		case r >= '0' && r <= '9':
			n, kind := 0, INT
			digits := func() {
				for i+n < len(src) && (src[i+n] >= '0' && src[i+n] <= '9') {
					n++
				}
			}
			digits()
			if i+n+1 < len(src) && src[i+n] == '.' && src[i+n+1] >= '0' && src[i+n+1] <= '9' {
				n++
				digits()
				kind = FLOAT
			}
			emit(kind, src[i:i+n], n)
		case r == '_' || unicode.IsLetter(r):
			n := w
			for i+n < len(src) {
				c, cw := utf8.DecodeRuneInString(src[i+n:])
				if c != '_' && !unicode.IsLetter(c) && !unicode.IsDigit(c) {
					break
				}
				n += cw
			}
			emit(IDENT, src[i:i+n], n)
		case r == '"':
			var b strings.Builder
			n := 1
			for {
				if i+n >= len(src) || src[i+n] == '\n' {
					return nil, &Error{Pos{line, col}, "unterminated string"}
				}
				c := src[i+n]
				if c == '"' {
					n++
					break
				}
				if c == '\\' && i+n+1 < len(src) {
					n++
					switch src[i+n] {
					case 'n':
						c = '\n'
					case 't':
						c = '\t'
					default:
						c = src[i+n]
					}
				}
				b.WriteByte(c)
				n++
			}
			emit(STRING, b.String(), n)
		default:
			op := ""
			for _, o := range operators {
				if strings.HasPrefix(src[i:], o) {
					op = o
					break
				}
			}
			if op == "" {
				return nil, &Error{Pos{line, col}, "unexpected character " + string(r)}
			}
			switch op {
			case "(", "[", "{":
				depth++
			case ")", "]", "}":
				depth--
			}
			emit(OP, op, len(op))
		}
	}
	toks = append(toks, Token{Kind: EOF, Pos: Pos{line, col}})
	return toks, nil
}
