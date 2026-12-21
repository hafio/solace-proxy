//go:build unix

package app

import (
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// Until the reload is built (WO-14) a SIGHUP is ignored: the default action
// would end the process with every connection cut. The test process is the
// witness: it is still here after the signal, and Signals did not get it.
func TestOSProcessIgnoresSIGHUPUntilTheReloadExists(t *testing.T) {
	p, done := OSProcess(model.BuildInfo{}, "/x")
	defer done()
	if err := syscall.Kill(os.Getpid(), syscall.SIGHUP); err != nil {
		t.Fatalf("kill: %v", err)
	}
	select {
	case sig := <-p.Signals:
		t.Fatalf("Signals delivered %v; a SIGHUP is not a stop", sig)
	case <-time.After(200 * time.Millisecond):
	}
}
