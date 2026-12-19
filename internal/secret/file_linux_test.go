//go:build linux

package secret

import (
	"errors"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestLoadFileRefusesAFIFOWithoutBlocking(t *testing.T) {
	p := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(p, 0o600); err != nil {
		t.Skipf("cannot create a FIFO here: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := LoadFile(p)
		done <- err
	}()
	select {
	case err := <-done:
		var se *Error
		if !errors.As(err, &se) || !strings.Contains(se.Reason, "not a regular file") {
			t.Errorf("error = %v, want not a regular file", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("LoadFile blocked on a FIFO")
	}
}
