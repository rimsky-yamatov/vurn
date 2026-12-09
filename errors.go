package main

import (
	"errors"
	"fmt"
)

// Pos is a source position.
type Pos struct{ Line, Col int }

// Error is a vurn error with a source position.
type Error struct {
	Pos Pos
	Msg string
}

func (e *Error) Error() string { return fmt.Sprintf("%d:%d: %s", e.Pos.Line, e.Pos.Col, e.Msg) }

func errf(format string, a ...any) error { return fmt.Errorf(format, a...) }

// at attaches a position to an error unless it already has one.
func at(p Pos, err error) error {
	var e *Error
	if err == nil || errors.As(err, &e) {
		return err
	}
	return &Error{p, err.Error()}
}
