package main

import (
	"regexp"
	"strconv"
	"strings"
)

// Window is "x !f[3x3]": reduce the neighbourhood of every element.
type Window struct {
	base
	X    Node
	Op   string
	Dims []int
	Wrap bool
}

func (*Window) isStage() {}

func (n *Window) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	a, ok := v.(*Array)
	if !ok || len(a.Shape) != len(n.Dims) {
		return nil, at(n.pos, errf("window needs a %d-D array", len(n.Dims)))
	}
	f := reducerFor(e, n.Op)
	out := &Array{Shape: a.Shape, Data: make([]Value, len(a.Data)), Axes: a.Axes}
	cells := size(n.Dims)
	for i := range out.Data {
		center := unravel(i, a.Shape)
		var vals []Value
	next:
		for c := range cells {
			idx := unravel(c, n.Dims)
			for d := range idx {
				idx[d] += center[d] - n.Dims[d]/2
				if n.Wrap {
					idx[d] = ((idx[d] % a.Shape[d]) + a.Shape[d]) % a.Shape[d]
				} else if idx[d] < 0 || idx[d] >= a.Shape[d] {
					continue next
				}
			}
			vals = append(vals, a.Data[ravel(idx, a.Shape)])
		}
		if out.Data[i], err = fold(n.Op, f, vals); err != nil {
			return nil, at(n.pos, err)
		}
	}
	return out, nil
}

var windowSpec = regexp.MustCompile(`^(\d+(?:x\d+)*)(wrap)?$`)

// window parses "[3x3]" or "[3x3 wrap]".
func (p *parser) window(x Node, op string, pos Pos) Node {
	p.expect("[")
	var b strings.Builder
	for !p.is("]") && p.peek().Kind != EOF {
		b.WriteString(p.next().Text)
	}
	m := windowSpec.FindStringSubmatch(b.String())
	if m == nil {
		p.fail("window must look like [3], [3x3] or [3x3 wrap]")
	}
	n := &Window{base: base{pos}, X: x, Op: op, Wrap: m[2] != ""}
	cells := 1
	for _, s := range strings.Split(m[1], "x") {
		d, err := strconv.Atoi(s)
		if err != nil || d%2 == 0 || d > 1001 || cells*d > 1_000_000 {
			p.fail("window sizes must be small odd numbers")
		}
		cells *= d
		n.Dims = append(n.Dims, d)
	}
	p.expect("]")
	return n
}
