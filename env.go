package main

// Env holds variables. Assignment is always local; lookup walks outward.
type Env struct {
	vars   map[string]Value
	parent *Env
	rt     *Runtime
}

// Runtime is state shared by all scopes.
type Runtime struct {
	funcs map[string]*Func
	depth int
}

func newEnv() *Env {
	return &Env{vars: map[string]Value{}, rt: &Runtime{funcs: map[string]*Func{}}}
}

func (e *Env) child() *Env { return &Env{vars: map[string]Value{}, parent: e, rt: e.rt} }

func (e *Env) lookup(name string) (Value, bool) {
	for s := e; s != nil; s = s.parent {
		if v, ok := s.vars[name]; ok {
			return v, true
		}
	}
	return nil, false
}
