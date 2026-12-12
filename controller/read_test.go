package controller

import (
	"testing"
	"time"

	"github.com/StarAurryon/lpedit-lib/model/pod"
)

// TestReadHoldsTheLock pins the point of Read: the callback runs with the model
// locked. A read outside the lock can see a message half applied, which is what
// moving the locking here was meant to prevent.
func TestReadHoldsTheLock(t *testing.T) {
	c := New().(*controller)

	// The probe blocks while the lock is held, so it can only report during the
	// callback if Read never took it.
	probe := make(chan struct{})
	var called bool

	c.Read(func(*pod.Pod) {
		called = true
		go func() {
			c.pod.LockData()
			c.pod.UnlockData()
			close(probe)
		}()
		select {
		case <-probe:
		case <-time.After(50 * time.Millisecond):
		}
	})

	if !called {
		t.Fatal("the callback was not run")
	}
	select {
	case <-probe:
		t.Fatal("the lock was free inside Read")
	default:
	}

	// And it is given back: a second Read would block forever otherwise.
	done := make(chan struct{})
	go func() {
		c.Read(func(*pod.Pod) {})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Read did not release the lock")
	}
}
