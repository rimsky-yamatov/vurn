package main

import (
	"strconv"
	"strings"
)

// Value is one of: nil (none), int64, float64, string, bool, *Array.
type Value any

func typeName(v Value) string {
	switch v.(type) {
	case nil:
		return "none"
	case int64:
		return "int"
	case float64:
		return "float"
	case string:
		return "str"
	case bool:
		return "bool"
	case *Array:
		return "array"
	}
	return "unknown"
}

// format renders a scalar value.
func format(v Value) string {
	switch x := v.(type) {
	case nil:
		return ""
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		s := strconv.FormatFloat(x, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eIN") {
			s += ".0"
		}
		return s
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case *Array:
		return x.String()
	}
	return "?"
}
