//go:build unix

package main

import (
	"os"
	"os/signal"
	"syscall"
)

func watchResize(ch chan<- struct{}) {
	sig := make(chan os.Signal, 4)
	signal.Notify(sig, syscall.SIGWINCH)
	go func() {
		for range sig {
			select {
			case ch <- struct{}{}:
			default:
			}
		}
	}()
}
