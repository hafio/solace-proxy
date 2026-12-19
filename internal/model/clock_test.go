package model

import (
	"testing"
	"time"
)

func TestSystemClock(t *testing.T) {
	c := NewSystemClock()
	before := time.Now()
	if now := c.Now(); now.Before(before) || now.After(time.Now()) {
		t.Errorf("Now() = %v, not between the surrounding reads", now)
	}

	tm := c.NewTimer(time.Millisecond)
	select {
	case <-tm.C():
	case <-time.After(5 * time.Second):
		t.Fatal("the timer did not fire")
	}
	if tm.Stop() {
		t.Error("Stop() on a fired timer must report false")
	}
	if tm.Reset(time.Hour) {
		t.Error("Reset() on a fired timer must report false (it was not active)")
	}
	if !tm.Stop() {
		t.Error("Stop() on a reset timer must report true")
	}

	tk := c.NewTicker(time.Millisecond)
	defer tk.Stop()
	for i := 0; i < 2; i++ {
		select {
		case <-tk.C():
		case <-time.After(5 * time.Second):
			t.Fatal("the ticker did not tick")
		}
	}
	tk.Reset(2 * time.Millisecond)
	select {
	case <-tk.C():
	case <-time.After(5 * time.Second):
		t.Fatal("the ticker did not tick after Reset")
	}
}
