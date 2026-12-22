//go:build unix

package app

import (
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// A SIGHUP is a reload trigger: it reaches Process.Reload and not Signals
// (which is a stop), and the default action, which would end the process with
// every connection cut, does not run. The test process is the witness: it is
// still here after the signal.
func TestOSProcessDeliversSIGHUPAsAReloadTrigger(t *testing.T) {
	p, done := OSProcess(model.BuildInfo{}, "/x")
	defer done()
	if p.Reload == nil {
		t.Fatal("OSProcess left Reload nil")
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGHUP); err != nil {
		t.Fatalf("kill: %v", err)
	}
	select {
	case sig := <-p.Reload:
		if sig != syscall.SIGHUP {
			t.Fatalf("Reload delivered %v, want SIGHUP", sig)
		}
	case sig := <-p.Signals:
		t.Fatalf("Signals delivered %v; a SIGHUP is not a stop", sig)
	case <-time.After(testkit.Wait):
		t.Fatalf("Reload did not deliver the SIGHUP within %v", testkit.Wait)
	}
}
