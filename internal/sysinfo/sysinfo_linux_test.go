//go:build linux

package sysinfo

import (
	"errors"
	"io"
	"os"
	"strings"
	"syscall"
	"testing"
)

// files is a fake read of /proc: a path maps to its content, or to an error
// when the content is "!".
func files(m map[string]string) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		v, ok := m[path]
		if !ok || v == "!" {
			return nil, os.ErrNotExist
		}
		return []byte(v), nil
	}
}

func TestOSReadsOnLinux(t *testing.T) {
	r := OS()
	fd, err := r.FdLimit()
	if err != nil || fd.Soft == 0 || fd.Hard < fd.Soft {
		t.Fatalf("FdLimit = %+v, %v", fd, err)
	}
	pr, err := r.PortRange()
	if err != nil || pr.Size() < 1 {
		t.Fatalf("PortRange = %+v, %v", pr, err)
	}
	// The pipe page limits and somaxconn are /proc files that a sandbox may
	// hide: the calls must run, and an error must say what failed.
	if _, err := r.Pipe(); err != nil && !strings.Contains(err.Error(), "sysinfo:") {
		t.Errorf("Pipe error = %v", err)
	}
	if _, err := r.Somaxconn(); err != nil && !strings.Contains(err.Error(), "sysinfo:") {
		t.Errorf("Somaxconn error = %v", err)
	}
}

func TestFdLimit(t *testing.T) {
	got, err := fdLimit(func(res int, l *syscall.Rlimit) error {
		if res != syscall.RLIMIT_NOFILE {
			t.Errorf("resource = %d, want RLIMIT_NOFILE", res)
		}
		l.Cur, l.Max = 1024, 4096
		return nil
	})
	if err != nil || got != (FdLimits{Soft: 1024, Hard: 4096}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	_, err = fdLimit(func(int, *syscall.Rlimit) error { return syscall.EPERM })
	if !errors.Is(err, syscall.EPERM) || !strings.Contains(err.Error(), "RLIMIT_NOFILE") {
		t.Fatalf("error = %v, want one that names RLIMIT_NOFILE and wraps EPERM", err)
	}
}

func TestPortRange(t *testing.T) {
	got, err := portRange(files(map[string]string{portRangePath: "32768\t60999\n"}))
	if err != nil || got != (PortRange{Low: 32768, High: 60999}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	for name, content := range map[string]string{
		"unreadable":  "!",
		"one field":   "32768\n",
		"not numbers": "low high\n",
		"reversed":    "60999 32768\n",
		"too high":    "1024 70000\n",
		"zero":        "0 100\n",
	} {
		if _, err := portRange(files(map[string]string{portRangePath: content})); err == nil || !strings.Contains(err.Error(), portRangePath) {
			t.Errorf("%s: error = %v, want one that names %s", name, err, portRangePath)
		}
	}
}

func TestSomaxconn(t *testing.T) {
	got, err := somaxconn(files(map[string]string{somaxconnPath: "4096\n"}))
	if err != nil || got != 4096 {
		t.Fatalf("got %d, %v", got, err)
	}
	for name, content := range map[string]string{"unreadable": "!", "not a number": "lots", "too large": "9999999999"} {
		if _, err := somaxconn(files(map[string]string{somaxconnPath: content})); err == nil || !strings.Contains(err.Error(), somaxconnPath) {
			t.Errorf("%s: error = %v, want one that names %s", name, err, somaxconnPath)
		}
	}
}

type closeCounter struct{ n *int }

func (c closeCounter) Close() error { *c.n++; return io.ErrClosedPipe }

func TestPipeProbe(t *testing.T) {
	closed := 0
	open := func() (io.Closer, io.Closer, error) { return closeCounter{&closed}, closeCounter{&closed}, nil }
	ok := map[string]string{pipeSoftPath: "16384\n", pipeHardPath: "0\n"}
	got, err := pipeProbe(open, files(ok))
	if err != nil || got != (Pipe{SoftPages: 16384, HardPages: 0}) || closed != 2 {
		t.Fatalf("got %+v, %v, %d closes; want both pipe ends closed", got, err, closed)
	}

	_, err = pipeProbe(func() (io.Closer, io.Closer, error) { return nil, nil, syscall.EMFILE }, files(ok))
	if !errors.Is(err, syscall.EMFILE) || !strings.Contains(err.Error(), "create a pipe") {
		t.Fatalf("open failure: error = %v", err)
	}
	for name, m := range map[string]map[string]string{
		"soft unreadable": {pipeSoftPath: "!", pipeHardPath: "0"},
		"hard unreadable": {pipeSoftPath: "16384", pipeHardPath: "!"},
		"hard not number": {pipeSoftPath: "16384", pipeHardPath: "x"},
	} {
		if _, err := pipeProbe(open, files(m)); err == nil || !strings.Contains(err.Error(), "pipe-user-pages") {
			t.Errorf("%s: error = %v, want one that names the pipe limit file", name, err)
		}
	}
}
