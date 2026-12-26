package main

import (
	"errors"
	"sync/atomic"
	"testing"
)

func TestParallelFor(t *testing.T) {
	var sum atomic.Int64
	err := parallelFor(4, 1000, 7, func(lo, hi int) error {
		for i := lo; i < hi; i++ {
			sum.Add(int64(i))
		}
		return nil
	})
	if err != nil || sum.Load() != 499500 {
		t.Fatal(sum.Load(), err)
	}
	first := errors.New("first")
	err = parallelFor(4, 100, 10, func(lo, _ int) error {
		if lo == 20 {
			return first
		}
		if lo > 20 {
			return errors.New("later")
		}
		return nil
	})
	if err != first {
		t.Fatal(err)
	}
}
