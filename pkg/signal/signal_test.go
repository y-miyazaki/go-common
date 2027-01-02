package signal

import (
	"os"
	ossignal "os/signal"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDetectSignal(t *testing.T) {
	var receivedSig os.Signal
	var wg sync.WaitGroup
	wg.Add(1)

	DetectSignal(func(sig os.Signal) {
		receivedSig = sig
		wg.Done()
	}, os.Interrupt)

	// Simulate sending signal
	go func() {
		time.Sleep(10 * time.Millisecond)
		pid := os.Getpid()
		process, err := os.FindProcess(pid)
		if err == nil {
			process.Signal(os.Interrupt)
		}
	}()

	wg.Wait()
	assert.Equal(t, os.Interrupt, receivedSig)
}

// A signal sent right after DetectSignal returns must reach the handler, not the default action.
// Not parallel: it changes GOMAXPROCS and the process signal disposition.
func TestDetectSignal_RegisteredOnReturn(t *testing.T) {
	// With one P the goroutine started by DetectSignal cannot run before the check below.
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	ossignal.Ignore(syscall.SIGUSR1)
	defer ossignal.Reset(syscall.SIGUSR1)

	DetectSignal(func(os.Signal) {}, syscall.SIGUSR1)

	assert.False(t, ossignal.Ignored(syscall.SIGUSR1))
}
