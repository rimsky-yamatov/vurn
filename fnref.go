package main

// FnRef is a function used by a stage: a name or a section like (>0).
type FnRef struct {
	Name string
	Args []Node // extra arguments after the element
	Op   string // section operator
	Rhs  Node
}

// bind evaluates the fixed operands once and returns a unary function.
func (f *FnRef) bind(e *Env) (func(Value) (Value, error), error) {
	if f.Op != "" {
		r, err := f.Rhs.Eval(e)
		if err != nil {
			return nil, err
		}
		return func(v Value) (Value, error) {
			return zip(v, r, func(x, y Value) (Value, error) { return binary(f.Op, x, y) })
		}, nil
	}
	extra, err := evalAll(e, f.Args)
	if err != nil {
		return nil, err
	}
	return func(v Value) (Value, error) {
		return e.apply(f.Name, append([]Value{v}, extra...))
	}, nil
}
