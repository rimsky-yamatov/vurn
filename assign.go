package main

type Assign struct {
	base
	Name string
	X    Node
}

func (n *Assign) Eval(e *Env) (Value, error) {
	v, err := n.X.Eval(e)
	if err != nil {
		return nil, err
	}
	e.vars[n.Name] = v
	return v, nil
}

// Define registers a function.
type Define struct {
	base
	F *Func
}

func (n *Define) Eval(e *Env) (Value, error) {
	e.rt.funcs[n.F.Name] = n.F
	return nil, nil
}

type Call struct {
	base
	Name string
	Args []Node
}

func (n *Call) Eval(e *Env) (Value, error) {
	args, err := evalAll(e, n.Args)
	if err != nil {
		return nil, err
	}
	v, err := e.apply(n.Name, args)
	return v, at(n.pos, err)
}

func evalAll(e *Env, nodes []Node) ([]Value, error) {
	out := make([]Value, len(nodes))
	for i, x := range nodes {
		v, err := x.Eval(e)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}
