package main

import (
	"sync"
	"sync/atomic"
)

// grain is the number of elements per chunk. It does not depend on the
// thread count, so chunked float sums give the same result on any machine.
const grain = 4096

// parallelFor runs f over [0, n) in chunks of the given size. The error of
// the earliest failing chunk is returned, as a sequential loop would.
func parallelFor(threads, n, size int, f func(lo, hi int) error) error {
	chunks := (n + size - 1) / size
	errs := make([]error, chunks)
	work := func(c int) {
		defer func() {
			if r := recover(); r != nil {
				errs[c] = errf("internal error: %v", r)
			}
		}()
		errs[c] = f(c*size, min(n, (c+1)*size))
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(max(threads, 1), chunks) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for c := int(next.Add(1)) - 1; c < chunks; c = int(next.Add(1)) - 1 {
				work(c)
			}
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
