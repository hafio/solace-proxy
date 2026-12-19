package fakebroker

import (
	"net"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/testkit"
)

func startBackend(t *testing.T, mode BackendMode, name string) (*Backend, string) {
	t.Helper()
	b := NewBackend(mode, name)
	l := testkit.Listen(t)
	b.Start(l)
	t.Cleanup(func() { _ = b.Close() })
	return b, testkit.Addr(l)
}

func TestBackendModes(t *testing.T) {
	t.Run("echo", func(t *testing.T) {
		_, addr := startBackend(t, BackendEcho, "n1")
		c := testkit.Dial(t, addr, testkit.Wait)
		if _, err := c.Write([]byte("ping")); err != nil {
			t.Fatal(err)
		}
		if got := testkit.ReadFull(t, c, 4, testkit.Wait); string(got) != "ping" {
			t.Errorf("echo = %q", got)
		}
	})
	t.Run("announce", func(t *testing.T) {
		_, addr := startBackend(t, BackendAnnounce, "broker-a1")
		c := testkit.Dial(t, addr, testkit.Wait)
		want := Announcement("broker-a1")
		if got := testkit.ReadFull(t, c, len(want), testkit.Wait); string(got) != want {
			t.Errorf("announcement = %q, want %q", got, want)
		}
		// After the name, the backend only reads.
		if _, err := c.Write([]byte("x")); err != nil {
			t.Fatal(err)
		}
		_ = c.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
		if n, _ := c.Read(make([]byte, 1)); n != 0 {
			t.Error("announce mode echoed")
		}
	})
	t.Run("sink", func(t *testing.T) {
		_, addr := startBackend(t, BackendSink, "n1")
		c := testkit.Dial(t, addr, testkit.Wait)
		if _, err := c.Write([]byte("data")); err != nil {
			t.Fatal(err)
		}
		_ = c.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
		if n, _ := c.Read(make([]byte, 1)); n != 0 {
			t.Error("sink mode wrote")
		}
	})
}

func TestBackendSetModeAndAccepted(t *testing.T) {
	b, addr := startBackend(t, BackendSink, "n1")
	b.SetMode(BackendAnnounce)
	c := testkit.Dial(t, addr, testkit.Wait)
	if got := testkit.ReadFull(t, c, 3, testkit.Wait); string(got) != "n1\n" {
		t.Errorf("after SetMode: %q", got)
	}
	if b.Accepted() != 1 {
		t.Errorf("Accepted = %d", b.Accepted())
	}
}

func TestBackendCloseDropsConnections(t *testing.T) {
	b, addr := startBackend(t, BackendEcho, "n1")
	c := testkit.Dial(t, addr, testkit.Wait)
	if _, err := c.Write([]byte("a")); err != nil {
		t.Fatal(err)
	}
	testkit.ReadFull(t, c, 1, testkit.Wait)
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	if err := testkit.ExpectClosed(t, c, testkit.Wait); err == nil {
		t.Error("connection still open")
	}
	if err := b.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
	if _, err := net.DialTimeout("tcp", addr, 200*time.Millisecond); err == nil {
		t.Error("backend still accepts")
	}
}

func TestBackendCloseBeforeStart(t *testing.T) {
	if err := NewBackend(BackendEcho, "n").Close(); err != nil {
		t.Error(err)
	}
}

func TestBackendModesList(t *testing.T) {
	if got := BackendModes(); len(got) != 3 {
		t.Errorf("modes = %v", got)
	}
}

func TestAnnounceWriteFailureEndsConnection(t *testing.T) {
	b := NewBackend(BackendAnnounce, "n")
	c1, c2 := net.Pipe()
	_ = c2.Close()
	b.wg.Add(1)
	b.serve(c1, BackendAnnounce) // the peer is gone: the write fails and serve returns
}
