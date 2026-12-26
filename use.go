package main

import (
	"os"
	"path/filepath"
)

// Use runs another file once, in the global scope. Paths are relative to
// the file that contains the use statement.
type Use struct {
	base
	Path string
}

func (n *Use) Eval(e *Env) (Value, error) {
	path := n.Path
	if !filepath.IsAbs(path) {
		path = filepath.Join(e.rt.dir, path)
	}
	path = filepath.Clean(path)
	if e.rt.used[path] {
		return nil, nil
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, at(n.pos, err)
	}
	if e.rt.used == nil {
		e.rt.used = map[string]bool{}
	}
	e.rt.used[path] = true
	old := e.rt.dir
	e.rt.dir = filepath.Dir(path)
	defer func() { e.rt.dir = old }()
	root := e
	for root.parent != nil {
		root = root.parent
	}
	if err := run(root, string(src), nil); err != nil {
		delete(e.rt.used, path)
		return nil, at(n.pos, errf("%s: %v", n.Path, err))
	}
	return nil, nil
}
