package fakebroker

import (
	"io"
	"net"
	"sync"
)

// BackendMode is what a Backend does with an accepted connection.
type BackendMode string

const (
	BackendEcho     BackendMode = "echo"     // write back what is read
	BackendSink     BackendMode = "sink"     // read and discard
	BackendAnnounce BackendMode = "announce" // write the node name and a newline, then sink
)

// BackendModes lists the modes.
func BackendModes() []BackendMode {
	return []BackendMode{BackendEcho, BackendSink, BackendAnnounce}
}

// Backend is the TCP side of a fake broker, the address the proxy relays
// client connections to. The announce mode lets a test see which node a
// connection reached.
type Backend struct {
	name string

	mu       sync.Mutex
	mode     BackendMode
	ln       net.Listener
	conns    map[net.Conn]struct{}
	accepted int
	closed   bool
	wg       sync.WaitGroup
}

// NewBackend returns a backend in the given mode; name is what announce
// mode writes.
func NewBackend(mode BackendMode, name string) *Backend {
	return &Backend{name: name, mode: mode, conns: map[net.Conn]struct{}{}}
}

// Announcement is the line announce mode writes for a node name.
func Announcement(name string) string { return name + "\n" }

// SetMode changes the mode for connections accepted from now on.
func (b *Backend) SetMode(m BackendMode) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.mode = m
}

// Accepted returns the number of connections accepted so far.
func (b *Backend) Accepted() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.accepted
}

// Start accepts connections on l in the background until Close.
func (b *Backend) Start(l net.Listener) {
	b.mu.Lock()
	b.ln = l
	b.wg.Add(1)
	b.mu.Unlock()
	go b.acceptLoop(l)
}

func (b *Backend) acceptLoop(l net.Listener) {
	defer b.wg.Done()
	for {
		c, err := l.Accept()
		if err != nil {
			return // the listener was closed
		}
		b.mu.Lock()
		if b.closed {
			b.mu.Unlock()
			_ = c.Close()
			return
		}
		b.accepted++
		mode := b.mode
		b.conns[c] = struct{}{}
		b.wg.Add(1)
		b.mu.Unlock()
		go b.serve(c, mode)
	}
}

func (b *Backend) serve(c net.Conn, mode BackendMode) {
	defer b.wg.Done()
	defer func() {
		_ = c.Close()
		b.mu.Lock()
		delete(b.conns, c)
		b.mu.Unlock()
	}()
	switch mode {
	case BackendEcho:
		_, _ = io.Copy(c, c)
	case BackendAnnounce:
		if _, err := io.WriteString(c, Announcement(b.name)); err != nil {
			return
		}
		_, _ = io.Copy(io.Discard, c)
	default:
		_, _ = io.Copy(io.Discard, c)
	}
}

// Close stops accepting, closes every open connection and waits for the
// goroutines. It is safe to call twice.
func (b *Backend) Close() error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil
	}
	b.closed = true
	ln := b.ln
	for c := range b.conns {
		_ = c.Close()
	}
	b.mu.Unlock()
	var err error
	if ln != nil {
		err = ln.Close()
	}
	b.wg.Wait()
	return err
}
