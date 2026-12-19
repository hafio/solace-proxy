package testkit

import (
	"errors"
	"fmt"
	"io"
	"net"
	"testing"
	"time"
)

// Wait is the default time the loopback helpers give an operation before they
// fail the test, so that a broken test fails instead of hanging.
const Wait = 5 * time.Second

// Listen opens a TCP listener on 127.0.0.1 with a port the system picks, and
// closes it when the test ends.
func Listen(t testing.TB) *net.TCPListener {
	t.Helper()
	l, err := listen()
	if err != nil {
		t.Fatalf("testkit: %v", err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l
}

// Addr returns the address of a listener as "127.0.0.1:port".
func Addr(l net.Listener) string {
	return l.Addr().String()
}

// Accept accepts one connection within wait and closes it when the test
// ends. It fails the test when nothing arrives in time.
func Accept(t testing.TB, l *net.TCPListener, wait time.Duration) net.Conn {
	t.Helper()
	c, err := acceptWithin(l, wait)
	if err != nil {
		t.Fatalf("testkit: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// Dial connects to addr within wait and closes the connection when the test
// ends. It fails the test when the connection cannot be made in time.
func Dial(t testing.TB, addr string, wait time.Duration) net.Conn {
	t.Helper()
	c, err := dialWithin(addr, wait)
	if err != nil {
		t.Fatalf("testkit: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// Pair returns the two ends of one loopback TCP connection: the client end
// and the accepted server end. Both close when the test ends.
func Pair(t testing.TB) (client, server net.Conn) {
	t.Helper()
	l := Listen(t)
	client = Dial(t, Addr(l), Wait)
	server = Accept(t, l, Wait)
	return client, server
}

// ReadFull reads exactly n bytes from c within wait and fails the test when
// it cannot.
func ReadFull(t testing.TB, c net.Conn, n int, wait time.Duration) []byte {
	t.Helper()
	b, err := readFullWithin(c, n, wait)
	if err != nil {
		t.Fatalf("testkit: %v", err)
	}
	return b
}

// ExpectClosed reads from c within wait and fails the test unless the read
// ends in an error because the peer closed or reset the connection (it fails
// when data arrives or the wait runs out). It returns the error the read
// ended with, so a test can look at whether it was an EOF or a reset.
func ExpectClosed(t testing.TB, c net.Conn, wait time.Duration) error {
	t.Helper()
	closeErr, err := readUntilClosed(c, wait)
	if err != nil {
		t.Fatalf("testkit: %v", err)
	}
	return closeErr
}

func listen() (*net.TCPListener, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen on 127.0.0.1:0: %w", err)
	}
	tl, ok := l.(*net.TCPListener)
	if !ok {
		_ = l.Close()
		return nil, fmt.Errorf("listen on 127.0.0.1:0: got %T, want *net.TCPListener", l)
	}
	return tl, nil
}

func acceptWithin(l *net.TCPListener, wait time.Duration) (net.Conn, error) {
	if err := l.SetDeadline(time.Now().Add(wait)); err != nil {
		return nil, fmt.Errorf("set accept deadline: %w", err)
	}
	c, err := l.Accept()
	if err != nil {
		return nil, fmt.Errorf("accept on %s within %v: %w", l.Addr(), wait, err)
	}
	if err := l.SetDeadline(time.Time{}); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("clear accept deadline: %w", err)
	}
	return c, nil
}

func dialWithin(addr string, wait time.Duration) (net.Conn, error) {
	c, err := net.DialTimeout("tcp", addr, wait)
	if err != nil {
		return nil, fmt.Errorf("dial %s within %v: %w", addr, wait, err)
	}
	return c, nil
}

func readFullWithin(c net.Conn, n int, wait time.Duration) ([]byte, error) {
	if err := c.SetReadDeadline(time.Now().Add(wait)); err != nil {
		return nil, fmt.Errorf("set read deadline: %w", err)
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(c, b); err != nil {
		return nil, fmt.Errorf("read %d bytes within %v: %w", n, wait, err)
	}
	if err := c.SetReadDeadline(time.Time{}); err != nil {
		return nil, fmt.Errorf("clear read deadline: %w", err)
	}
	return b, nil
}

// readUntilClosed reads one byte. It returns the error that ended the read
// when the peer closed or reset the connection (closeErr), and err for
// anything else: data, or a deadline that passed.
func readUntilClosed(c net.Conn, wait time.Duration) (closeErr, err error) {
	if e := c.SetReadDeadline(time.Now().Add(wait)); e != nil {
		return nil, fmt.Errorf("set read deadline: %w", e)
	}
	var one [1]byte
	n, rerr := c.Read(one[:])
	if n > 0 {
		return nil, fmt.Errorf("read %d unexpected byte(s) from a connection that should be closed", n)
	}
	var ne net.Error
	if errors.As(rerr, &ne) && ne.Timeout() {
		return nil, fmt.Errorf("connection still open after %v, expected it to be closed: %w", wait, rerr)
	}
	return rerr, nil
}
