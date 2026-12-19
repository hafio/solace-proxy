package testkit

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"runtime"
	"strings"
	"testing"
	"time"
)

// fakeTB records a Fatalf instead of failing the test, so the failure paths
// of the helpers can be tested. Fatalf ends the goroutine, as the real one
// does.
type fakeTB struct {
	testing.TB
	msg    string
	failed bool
}

func (f *fakeTB) Helper() {}

func (f *fakeTB) Cleanup(func()) {}

func (f *fakeTB) Fatalf(format string, args ...any) {
	f.msg = fmt.Sprintf(format, args...)
	f.failed = true
	runtime.Goexit()
}

// failsWith runs fn on a goroutine of its own with a fakeTB and returns what
// the fakeTB recorded.
func failsWith(fn func(tb *fakeTB)) *fakeTB {
	tb := &fakeTB{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn(tb)
	}()
	<-done
	return tb
}

func TestPairRoundTrip(t *testing.T) {
	client, server := Pair(t)
	if _, err := client.Write([]byte("ping")); err != nil {
		t.Fatalf("client write: %v", err)
	}
	if got := ReadFull(t, server, 4, Wait); !bytes.Equal(got, []byte("ping")) {
		t.Errorf("server read %q, want ping", got)
	}
	if _, err := server.Write([]byte("pong")); err != nil {
		t.Fatalf("server write: %v", err)
	}
	if got := ReadFull(t, client, 4, Wait); !bytes.Equal(got, []byte("pong")) {
		t.Errorf("client read %q, want pong", got)
	}
}

func TestListenIsLoopbackWithAFreshPort(t *testing.T) {
	a, b := Listen(t), Listen(t)
	for _, l := range []*net.TCPListener{a, b} {
		host, port, err := net.SplitHostPort(Addr(l))
		if err != nil {
			t.Fatalf("Addr() = %q: %v", Addr(l), err)
		}
		if host != "127.0.0.1" || port == "0" || port == "" {
			t.Errorf("Addr() = %q, want 127.0.0.1 and a real port", Addr(l))
		}
	}
	if Addr(a) == Addr(b) {
		t.Errorf("two listeners share the address %s", Addr(a))
	}
}

func TestAcceptWithinTimesOut(t *testing.T) {
	l := Listen(t)
	start := time.Now()
	c, err := acceptWithin(l, 50*time.Millisecond)
	if err == nil {
		_ = c.Close()
		t.Fatal("acceptWithin returned a connection nobody made")
	}
	var ne net.Error
	if !errors.As(err, &ne) || !ne.Timeout() {
		t.Errorf("error = %v, want a timeout", err)
	}
	if !strings.Contains(err.Error(), Addr(l)) {
		t.Errorf("error %q should name the listener address", err)
	}
	if time.Since(start) > Wait {
		t.Error("acceptWithin did not honour its deadline")
	}
}

func TestDialWithinRefused(t *testing.T) {
	l, err := listen()
	if err != nil {
		t.Fatal(err)
	}
	addr := Addr(l)
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	c, err := dialWithin(addr, 2*time.Second)
	if err == nil {
		_ = c.Close()
		t.Fatalf("dialWithin(%s) connected to a closed port", addr)
	}
	if !strings.Contains(err.Error(), addr) {
		t.Errorf("error %q should name the address", err)
	}
}

func TestReadFullWithin(t *testing.T) {
	client, server := Pair(t)
	if _, err := client.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}
	got, err := readFullWithin(server, 3, time.Second)
	if err != nil || string(got) != "abc" {
		t.Fatalf("readFullWithin = %q, %v; want abc", got, err)
	}
	// Nothing more is coming: the read must fail at its deadline.
	if _, err := readFullWithin(server, 1, 50*time.Millisecond); err == nil {
		t.Error("readFullWithin returned data that was never sent")
	}
	// The peer closes early: a short read is an error that names what failed.
	if _, err := client.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	_, err = readFullWithin(server, 2, time.Second)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("error = %v, want it to wrap io.ErrUnexpectedEOF", err)
	}
}

func TestReadUntilClosed(t *testing.T) {
	t.Run("closed by the peer", func(t *testing.T) {
		client, server := Pair(t)
		if err := client.Close(); err != nil {
			t.Fatal(err)
		}
		closeErr, err := readUntilClosed(server, time.Second)
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if closeErr == nil {
			t.Error("closeErr = nil, want the error that ended the read")
		}
	})
	t.Run("data arrives", func(t *testing.T) {
		client, server := Pair(t)
		if _, err := client.Write([]byte("x")); err != nil {
			t.Fatal(err)
		}
		if _, err := readUntilClosed(server, time.Second); err == nil {
			t.Error("data on the connection must be reported as an error")
		}
	})
	t.Run("still open", func(t *testing.T) {
		_, server := Pair(t)
		_, err := readUntilClosed(server, 50*time.Millisecond)
		if err == nil || !strings.Contains(err.Error(), "still open") {
			t.Errorf("err = %v, want a still-open error", err)
		}
	})
}

func TestExpectClosed(t *testing.T) {
	client, server := Pair(t)
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}
	if err := ExpectClosed(t, client, Wait); err == nil {
		t.Error("ExpectClosed must return the error that ended the read")
	}
}

func TestHelpersFailTheTestInsteadOfHanging(t *testing.T) {
	l := Listen(t)
	closed, err := listen()
	if err != nil {
		t.Fatal(err)
	}
	closedAddr := Addr(closed)
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	_, server := Pair(t)

	tests := []struct {
		name string
		fn   func(tb *fakeTB)
		want string
	}{
		{"Accept with nobody dialling", func(tb *fakeTB) { Accept(tb, l, 20*time.Millisecond) }, "accept on"},
		{"Dial to a closed port", func(tb *fakeTB) { Dial(tb, closedAddr, time.Second) }, "dial "},
		{"ReadFull with no data", func(tb *fakeTB) { ReadFull(tb, server, 1, 20*time.Millisecond) }, "read 1 bytes"},
		{"ExpectClosed on an open connection", func(tb *fakeTB) { _ = ExpectClosed(tb, server, 20*time.Millisecond) }, "still open"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tb := failsWith(tt.fn)
			if !tb.failed || !strings.Contains(tb.msg, tt.want) {
				t.Errorf("failed = %v, message %q; want a failure containing %q", tb.failed, tb.msg, tt.want)
			}
		})
	}
}

func TestDeadlineErrorsOnClosedSockets(t *testing.T) {
	l, err := listen()
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := acceptWithin(l, time.Second); err == nil {
		t.Error("acceptWithin on a closed listener must fail")
	}

	client, _ := Pair(t)
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := readFullWithin(client, 1, time.Second); err == nil {
		t.Error("readFullWithin on a closed connection must fail")
	}
	if _, err := readUntilClosed(client, time.Second); err == nil {
		t.Error("readUntilClosed on a closed connection must fail to set its deadline")
	}
}
