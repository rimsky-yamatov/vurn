package main

import (
	"slices"
	"strings"
)

func oneVector(name string, args []Value) (*Array, error) {
	if err := arity(name, args, 1); err != nil {
		return nil, err
	}
	a, ok := args[0].(*Array)
	if !ok || len(a.Shape) != 1 {
		return nil, errf("%s needs a 1-D array", name)
	}
	return a, nil
}

func init() {
	builtins["sort"] = func(args []Value) (Value, error) {
		a, err := oneVector("sort", args)
		if err != nil {
			return nil, err
		}
		out, err := sortValues(a.Data, 1)
		return vector(out), err
	}
	builtins["rev"] = func(args []Value) (Value, error) {
		a, err := oneVector("rev", args)
		if err != nil {
			return nil, err
		}
		out := slices.Clone(a.Data)
		slices.Reverse(out)
		return vector(out), nil
	}
	builtins["uniq"] = func(args []Value) (Value, error) {
		a, err := oneVector("uniq", args)
		if err != nil {
			return nil, err
		}
		seen := map[Value]bool{}
		out := []Value{}
		for _, v := range a.Data {
			if !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
		return vector(out), nil
	}
	builtins["has"] = func(args []Value) (Value, error) {
		if err := arity("has", args, 2); err != nil {
			return nil, err
		}
		return zip(args[0], args[1], func(x, y Value) (Value, error) {
			s, ok1 := x.(string)
			t, ok2 := y.(string)
			if !ok1 || !ok2 {
				return nil, errf("has needs strings")
			}
			return strings.Contains(s, t), nil
		})
	}
	builtins["split"] = func(args []Value) (Value, error) {
		if err := arity("split", args, 2); err != nil {
			return nil, err
		}
		s, ok1 := args[0].(string)
		t, ok2 := args[1].(string)
		if !ok1 || !ok2 {
			return nil, errf("split needs strings")
		}
		out := []Value{}
		for _, part := range strings.Split(s, t) {
			out = append(out, part)
		}
		return vector(out), nil
	}
	builtins["join"] = func(args []Value) (Value, error) {
		if err := arity("join", args, 2); err != nil {
			return nil, err
		}
		a, err := oneVector("join", args[:1])
		if err != nil {
			return nil, err
		}
		sep, ok := args[1].(string)
		if !ok {
			return nil, errf("join needs a str separator")
		}
		parts := make([]string, len(a.Data))
		for i, v := range a.Data {
			parts[i] = format(v)
		}
		return strings.Join(parts, sep), nil
	}
}
