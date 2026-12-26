package main

import (
	"io"
	"os"
	"strconv"
	"strings"
)

// Input is "in kind" or "in kind \"file\"".
type Input struct {
	base
	Kind string
	Path Node
}

func (n *Input) Eval(e *Env) (Value, error) {
	single := n.Kind == "int" || n.Kind == "float" || n.Kind == "str"
	var text string
	var err error
	switch {
	case n.Path != nil:
		var p Value
		if p, err = n.Path.Eval(e); err == nil {
			path, ok := p.(string)
			if !ok {
				return nil, at(n.pos, errf("file name must be str"))
			}
			var b []byte
			b, err = os.ReadFile(path)
			text = string(b)
		}
		if single {
			text, _, _ = strings.Cut(text, "\n")
		}
	case single:
		text, err = e.rt.in.ReadString('\n')
		if err == io.EOF && text != "" {
			err = nil
		}
	default:
		var b []byte
		b, err = io.ReadAll(e.rt.in)
		text = string(b)
	}
	if err != nil {
		return nil, at(n.pos, err)
	}
	v, err := convert(n.Kind, text)
	return v, at(n.pos, err)
}

func convert(kind, text string) (Value, error) {
	switch kind {
	case "str":
		return strings.TrimRight(text, "\r\n"), nil
	case "csv":
		return parseCSV(text)
	case "lines":
		text = strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
		out := []Value{}
		if text != "" {
			for _, l := range strings.Split(text, "\n") {
				out = append(out, l)
			}
		}
		return vector(out), nil
	case "int":
		return parseNumber("int", strings.TrimSpace(text))
	case "float":
		return parseNumber("float", strings.TrimSpace(text))
	}
	out := []Value{}
	for _, field := range strings.Fields(text) {
		v, err := parseNumber(strings.TrimSuffix(kind, "s"), field)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return vector(out), nil
}

func parseNumber(kind, s string) (Value, error) {
	if kind == "int" {
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return i, nil
		}
	} else if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f, nil
	}
	return nil, errf("invalid %s in input: %q", kind, s)
}

func init() {
	kinds := map[string]bool{"int": true, "float": true, "str": true, "ints": true, "floats": true, "lines": true, "csv": true}
	parseInput = func(p *parser) Node {
		t := p.next() // "in"
		n := &Input{base: base{t.Pos}, Kind: "lines"}
		if k := p.peek(); k.Kind == IDENT && kinds[k.Text] {
			p.next()
			n.Kind = k.Text
		} else if k.Kind != STRING {
			p.fail("expected int, float, str, ints, floats, lines, csv or a file name")
		}
		if p.peek().Kind == STRING {
			n.Path = p.primary()
		}
		return n
	}
}
