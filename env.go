package main

import (
	"bufio"
	"io"
	"os"
	"runtime"
	"time"
)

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
	args  []Value             // command line arguments after the program
	sleep func(time.Duration) // replaced in tests

	dir  string          // base directory for use
	used map[string]bool // files already loaded

	threads       int
	deterministic bool
	in            *bufio.Reader
	out           io.Writer
	errw          io.Writer
}

func newEnv() *Env {
	return &Env{vars: map[string]Value{}, rt: &Runtime{
		funcs: map[string]*Func{},
		in:    bufio.NewReader(os.Stdin),
		out:   os.Stdout,
		errw:  os.Stderr,

		sleep:   time.Sleep,
		threads: runtime.NumCPU(),
	}}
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
