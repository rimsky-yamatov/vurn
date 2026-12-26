package main

import (
	"bufio"
	"io"
	"maps"
	"strings"
	"sync"
)

// ParallelMap is "x &f": apply f to every element on several threads.
type ParallelMap struct {
	base
	X Node
	F *FnRef
}

func (*ParallelMap) isStage() {}

type lockedWriter struct {
	mu *sync.Mutex
	w  io.Writer
}

func (l lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// fork gives a worker its own recursion counter and function table.
// Standard input is not available inside a parallel map.
func (e *Env) fork(mu *sync.Mutex) *Env {
	rt := *e.rt
	rt.funcs = maps.Clone(e.rt.funcs)
	rt.threads = 1 // no nested parallelism
	rt.in = bufio.NewReader(strings.NewReader(""))
	rt.out = lockedWriter{mu, e.rt.out}
	rt.errw = lockedWriter{mu, e.rt.errw}
	return &Env{vars: map[string]Value{}, parent: e, rt: &rt}
}

func (n *ParallelMap) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	a, ok := v.(*Array)
	if !ok {
		return nil, at(n.pos, errf("& needs an array"))
	}
	out := make([]Value, len(a.Data))
	var mu sync.Mutex
	chunk := max(1, len(out)/(max(1, e.rt.threads)*8))
	err = parallelFor(e.rt.threads, len(out), chunk, func(lo, hi int) error {
		f, err := n.F.bind(e.fork(&mu))
		if err != nil {
			return err
		}
		for i := lo; i < hi; i++ {
			if out[i], err = f(a.Data[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, at(n.pos, err)
	}
	if len(out) > 0 {
		if first, ok := out[0].(*Array); ok {
			// Array results become extra trailing dimensions.
			s, err := stack(out)
			if err != nil || len(a.Shape) != 1 {
				return nil, at(n.pos, errf("results of & must share one shape (%v) over a 1-D input", first.Shape))
			}
			return s, nil
		}
	}
	return &Array{Shape: a.Shape, Data: out, Axes: a.Axes}, nil
}

func init() {
	stages["&"] = func(p *parser, x Node, pos Pos) Node {
		return &ParallelMap{base{pos}, x, p.fnRef()}
	}
}
