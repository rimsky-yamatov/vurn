package main

type builtin func(args []Value) (Value, error)

var builtins = map[string]builtin{}

const maxDepth = 10000

// apply calls a user function or builtin by name.
func (e *Env) apply(name string, args []Value) (Value, error) {
	if f, ok := e.rt.funcs[name]; ok {
		if len(args) != len(f.Params) {
			return nil, errf("%s takes %d argument(s), got %d", name, len(f.Params), len(args))
		}
		if e.rt.depth >= maxDepth {
			return nil, errf("recursion too deep in %s", name)
		}
		e.rt.depth++
		defer func() { e.rt.depth-- }()
		root := e
		for root.parent != nil {
			root = root.parent
		}
		// Globals are shared; the runtime is the caller's, which may be a fork.
		scope := &Env{vars: map[string]Value{}, parent: root, rt: e.rt}
		for i, p := range f.Params {
			scope.vars[p] = args[i]
		}
		var res Value
		for _, s := range f.Body {
			v, err := s.Eval(scope)
			if err != nil {
				return nil, err
			}
			res = v
		}
		return res, nil
	}
	if name == "args" && len(args) == 0 {
		return vector(e.rt.args), nil
	}
	if b, ok := builtins[name]; ok {
		return b(args)
	}
	return nil, errf("unknown function %q%s", name, e.suggest(name))
}
