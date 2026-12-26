package main

import (
	"regexp"
	"strconv"
	"strings"
)

// Window is "x !f[3x3]": reduce the neighbourhood of every element.
type Window struct {
	base
	X     Node
	Op    string
	Dims  []int
	Wrap  bool
	Valid bool // only full windows; the result is smaller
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
	shape := a.Shape
	if n.Valid {
		shape = make([]int, len(a.Shape))
		for d := range shape {
			shape[d] = max(0, a.Shape[d]-n.Dims[d]+1)
		}
	}
	out := &Array{Shape: shape, Data: make([]Value, size(shape)), Axes: a.Axes}
	cells := size(n.Dims)
	threads := 1
	if pureReducer(n.Op) && len(out.Data)*cells >= 2*grain {
		threads = e.rt.threads
	}
	err = parallelFor(threads, len(out.Data), max(1, grain/cells), func(lo, hi int) error {
		for i := lo; i < hi; i++ {
			center := unravel(i, shape)
			var vals []Value
		next:
			for c := range cells {
				idx := unravel(c, n.Dims)
				for d := range idx {
					idx[d] += center[d]
					if !n.Valid {
						idx[d] -= n.Dims[d] / 2
					}
					if n.Wrap {
						idx[d] = ((idx[d] % a.Shape[d]) + a.Shape[d]) % a.Shape[d]
					} else if idx[d] < 0 || idx[d] >= a.Shape[d] {
						continue next
					}
				}
				vals = append(vals, a.Data[ravel(idx, a.Shape)])
			}
			v, err := aggregate(n.Op, f, vals)
			if err != nil {
				return err
			}
			out.Data[i] = v
		}
		return nil
	})
	if err != nil {
		return nil, at(n.pos, err)
	}
	return out, nil
}

var windowSpec = regexp.MustCompile(`^(\d+(?:x\d+)*)(wrap|valid)?$`)

// window parses "[3x3]", "[3x3 wrap]" or "[3 valid]".
// Even sizes are allowed only with valid, which needs no centre.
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
	n := &Window{base: base{pos}, X: x, Op: op, Wrap: m[2] == "wrap", Valid: m[2] == "valid"}
	cells := 1
	for _, s := range strings.Split(m[1], "x") {
		d, err := strconv.Atoi(s)
		if err != nil || d < 1 || d%2 == 0 && !n.Valid || d > 1001 || cells*d > 1_000_000 {
			p.fail("window sizes must be small; only valid allows even sizes")
		}
		cells *= d
		n.Dims = append(n.Dims, d)
	}
	p.expect("]")
	return n
}
