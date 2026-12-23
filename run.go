package main

// run parses and evaluates src, calling show for each expression result.
func run(env *Env, src string, show func(Value)) error {
	prog, err := parse(src)
	if err != nil {
		return err
	}
	for _, n := range prog {
		v, err := n.Eval(env)
		if err != nil {
			return at(n.Position(), err)
		}
		switch n.(type) {
		case *Assign, *Define, *Sink:
		default:
			if show != nil {
				show(v)
			}
		}
	}
	return nil
}
