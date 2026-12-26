package main

import (
	"io"
	"os"
	"strings"
)

// Sink is "x -> out" or "x ->> out \"file\"". It returns x unchanged.
type Sink struct {
	base
	X      Node
	Stream string // "out" or "err"
	Path   Node   // nil for the standard stream
	Append bool
	Every  Node // seconds between lines, or nil
}

func (*Sink) isStage() {}

func (n *Sink) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	text := render(v)
	if n.Path == nil {
		w := e.rt.out
		if n.Stream == "err" {
			w = e.rt.errw
		}
		if n.Every != nil {
			return v, at(n.pos, n.paced(e, w, text))
		}
		_, err = io.WriteString(w, text)
		return v, at(n.pos, err)
	}
	p, err := n.Path.Eval(e)
	if err != nil {
		return nil, err
	}
	path, ok := p.(string)
	if !ok {
		return nil, at(n.pos, errf("file name must be str"))
	}
	flags := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if n.Append {
		flags = os.O_CREATE | os.O_WRONLY | os.O_APPEND
	}
	f, err := os.OpenFile(path, flags, 0o644)
	if err != nil {
		return nil, at(n.pos, err)
	}
	_, err = f.WriteString(text)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return v, at(n.pos, err)
}

// render formats a value for -> out: one line per element or row.
func render(v Value) string {
	a, ok := v.(*Array)
	if !ok {
		return format(v) + "\n"
	}
	var b strings.Builder
	if len(a.Shape) == 1 {
		for _, x := range a.Data {
			b.WriteString(format(x) + "\n")
		}
		return b.String()
	}
	cols := a.Shape[len(a.Shape)-1]
	rows := a.Shape[len(a.Shape)-2]
	for i := range size(a.Shape[:len(a.Shape)-1]) {
		if i > 0 && i%rows == 0 {
			b.WriteByte('\n')
		}
		cells := make([]string, cols)
		for j := range cells {
			cells[j] = format(a.Data[i*cols+j])
		}
		b.WriteString(strings.Join(cells, " ") + "\n")
	}
	return b.String()
}

func init() {
	for _, op := range []string{"->", "->>"} {
		appendMode := op == "->>"
		stages[op] = func(p *parser, x Node, pos Pos) Node {
			s := &Sink{base: base{pos}, X: x, Append: appendMode}
			if !p.is("out") && !p.is("err") {
				p.fail("expected out or err")
			}
			s.Stream = p.next().Text
			if p.peek().Kind == STRING {
				s.Path = p.primary()
			}
			if p.accept("every") {
				if s.Path != nil {
					p.fail("every works only with the standard streams")
				}
				s.Every = p.unary()
			}
			return s
		}
	}
}
