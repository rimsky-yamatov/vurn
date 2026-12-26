package main

import "strings"

// text registers an element-wise function of n string arguments.
func text(name string, n int, f func(s []string) Value) {
	builtins[name] = func(args []Value) (Value, error) {
		if err := arity(name, args, n); err != nil {
			return nil, err
		}
		return each(args[0], func(v Value) (Value, error) {
			if v == nil {
				return nil, nil
			}
			s := make([]string, n)
			for i, a := range append([]Value{v}, args[1:]...) {
				str, ok := a.(string)
				if !ok {
					return nil, errf("%s needs strings, got %s", name, typeName(a))
				}
				s[i] = str
			}
			return f(s), nil
		})
	}
}

func init() {
	text("upper", 1, func(s []string) Value { return strings.ToUpper(s[0]) })
	text("lower", 1, func(s []string) Value { return strings.ToLower(s[0]) })
	text("trim", 1, func(s []string) Value { return strings.TrimSpace(s[0]) })
	text("starts", 2, func(s []string) Value { return strings.HasPrefix(s[0], s[1]) })
	text("ends", 2, func(s []string) Value { return strings.HasSuffix(s[0], s[1]) })
	text("replace", 3, func(s []string) Value { return strings.ReplaceAll(s[0], s[1], s[2]) })
}
