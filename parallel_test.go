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

func TestParallelReduce(t *testing.T) {
	check(t, "x = 1..100000\nx !+; x !max; (x * 2) !+", "5000050000\n100000\n10000100000")
	check(t, "[1 2 6] !mean", "3.0")
}

func TestParallelMap(t *testing.T) {
	check(t, "sq(n) = n * n\n1..200 &sq !+", "2686700")
	check(t, "pair(n) = [n n]\n1..2 &pair", "[[1 1] [2 2]]")
	if _, err := evalString("bad(n) = n // 0\n1..100 &bad"); err == nil {
		t.Error("expected error")
	}
}
