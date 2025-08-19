package util

import (
	"os"
	"os/signal"
	"slices"
)

func WaitForCloseSignal() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	<-sig
}

func Map[T, U any](list []T, f func(T) U) []U {
	return slices.Collect(func(yield func(U) bool) {
		for a := range slices.Values(list) {
			if !yield(f(a)) {
				return
			}
		}
	})
}
