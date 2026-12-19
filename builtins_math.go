package main

import (
	"math"
	"strconv"
	"strings"
)

func number(name string, v Value) (float64, error) {
	if f, ok := toFloat(v); ok {
		return f, nil
	}
	return 0, errf("%s needs a number, got %s", name, typeName(v))
}

func init() {
	scalar("int", func(v Value) (Value, error) {
		switch x := v.(type) {
		case int64:
			return x, nil
		case float64:
			if math.IsNaN(x) || x >= math.MaxInt64 || x < math.MinInt64 {
				return nil, errOverflow
			}
			return int64(x), nil
		case string:
			i, err := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
			if err != nil {
				return nil, errf("cannot convert %q to int", x)
			}
			return i, nil
		case bool:
			return boolToInt(x), nil
		}
		return nil, errf("cannot convert to int")
	})
	scalar("float", func(v Value) (Value, error) {
		if s, ok := v.(string); ok {
			f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
			if err != nil {
				return nil, errf("cannot convert %q to float", s)
			}
			return f, nil
		}
		f, err := number("float", v)
		return f, err
	})
	scalar("str", func(v Value) (Value, error) { return format(v), nil })
	scalar("abs", func(v Value) (Value, error) {
		if i, ok := v.(int64); ok {
			if i < 0 {
				return intOp("-", 0, i)
			}
			return i, nil
		}
		f, err := number("abs", v)
		return math.Abs(f), err
	})
	for name, f := range map[string]func(float64) float64{"sqrt": math.Sqrt, "log": math.Log} {
		scalar(name, func(v Value) (Value, error) {
			x, err := number(name, v)
			return f(x), err
		})
	}
	for name, want := range map[string]bool{"even": true, "odd": false} {
		scalar(name, func(v Value) (Value, error) {
			i, ok := v.(int64)
			if !ok {
				return nil, errf("%s needs an int", name)
			}
			return (i%2 == 0) == want, nil
		})
	}
}
