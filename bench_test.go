package main

import (
	"fmt"
	"runtime"
	"testing"
)

func BenchmarkThreads(b *testing.B) {
	for _, threads := range []int{1, runtime.NumCPU()} {
		b.Run(fmt.Sprintf("threads=%d", threads), func(b *testing.B) {
			env := newEnv()
			env.rt.threads = threads
			if err := run(env, "x = 1..1000000", nil); err != nil {
				b.Fatal(err)
			}
			b.ResetTimer()
			for range b.N {
				if err := run(env, "(x * x) !+", nil); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
