// Package signal provides OS signal handling utilities.
package signal

import (
	"os"
	"os/signal"
)

// DetectSignal detects signals and sets func to process for a specific signal.
// Pass syscall.SIGTERM or os.Interrupt to describe what to do when the target container or OS stops.
// SIGKILL cannot be caught. The signals are registered when DetectSignal returns.
func DetectSignal(f func(sig os.Signal), sig ...os.Signal) {
	// Register before returning: a signal that arrives right after the call must not take the default action.
	s := make(chan os.Signal, 1)
	signal.Notify(s, sig...)
	go func() {
		defer signal.Stop(s)
		receivedSig := <-s
		f(receivedSig)
	}()
}
