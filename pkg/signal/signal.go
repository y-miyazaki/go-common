// Package signal provides OS signal handling utilities.
package signal

import (
	"os"
	"os/signal"
)

// DetectSignal detects signals and sets func to process for a specific signal.
// Pass syscall.SIGTERM or os.Interrupt to describe what to do when the target container or OS stops.
// SIGKILL cannot be caught.
func DetectSignal(f func(sig os.Signal), sig ...os.Signal) {
	go func() {
		s := make(chan os.Signal, 1)
		signal.Notify(s, sig...)
		defer signal.Stop(s)
		receivedSig := <-s
		f(receivedSig)
	}()
}
