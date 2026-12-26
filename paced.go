package main

import (
	"io"
	"strings"
	"time"
)

// paced writes one line at a time, waiting between lines: -> out every 1
func (n *Sink) paced(e *Env, w io.Writer, text string) error {
	v, err := n.Every.Eval(e)
	if err != nil {
		return err
	}
	sec, ok := toFloat(v)
	if !ok || !(sec >= 0 && sec <= 3600) {
		return errf("every needs seconds from 0 to 3600")
	}
	for i, line := range strings.SplitAfter(strings.TrimSuffix(text, "\n"), "\n") {
		if i > 0 {
			e.rt.sleep(time.Duration(sec * float64(time.Second)))
		}
		if _, err := io.WriteString(w, strings.TrimSuffix(line, "\n")+"\n"); err != nil {
			return err
		}
	}
	return nil
}
