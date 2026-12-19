package proxy

import (
	"crypto/tls"
	"errors"
	"io"
	"net"
	"time"
)

// PeekLimit is the most bytes one peek reads and records (design 6.3: 66
// KiB). A ClientHello is at most 65536 bytes plus its handshake and record
// headers (F-G6), so a complete hello always fits; a client that has sent
// this much without one is not speaking TLS (E51).
const PeekLimit = 66 * 1024

// HelloKind classifies what the peek read from the client (design 6.3).
type HelloKind uint8

const (
	// HelloNotTLS is everything that is not a complete, well-formed
	// ClientHello and not a timeout: plain text, an SSLv2 hello, a malformed
	// hello, a client that closed or reset during the peek, PeekLimit bytes
	// without a hello (E51). It is the zero value, so a result nobody filled
	// in rejects.
	HelloNotTLS HelloKind = iota

	// HelloTimeout is a client that did not complete its ClientHello before
	// the deadline of the peek.
	HelloTimeout

	// HelloNoSNI is a ClientHello without a server name.
	HelloNoSNI

	// HelloSNI is a ClientHello with a server name.
	HelloSNI
)

// PeekResult is what one peek learned. The zero value rejects.
type PeekResult struct {
	// Kind is the outcome class.
	Kind HelloKind

	// ServerName is the SNI name exactly as the client sent it; it is set only
	// for HelloSNI. It is client input: it reaches a log only through
	// model.SNIText, as a quoted attribute, and never a metric label (design
	// 6.3).
	ServerName string

	// Recorded holds every byte the peek read from the client, in order.
	// Nothing else was consumed from the connection, so on a path that relays
	// the caller writes all of it to the upstream with one plain Write, under
	// a write deadline, before the copy starts (F-G5).
	Recorded []byte
}

// Peek reads the start of a client connection until crypto/tls has parsed a
// ClientHello and reports the server name in it (design 6.3, E4, F-G6). The
// proxy does not terminate TLS: a tls.Server runs over a recording connection
// whose Write fails and whose Close does nothing, and its GetConfigForClient
// callback, which runs before any server write, stops the handshake. No alert
// and no other byte reaches the client, and no certificate or key exists.
//
// deadline is the one absolute read deadline of the whole peek: Peek sets it
// once, the recording connection ignores every deadline call of the TLS
// stack, and Peek clears it before it returns, on every path. The caller
// passes the earlier of its peek_timeout and its handshake deadline. At most
// PeekLimit bytes are read. The zero time would mean no deadline, a peek
// that a silent client holds open for ever, so it is refused: nothing is
// read and the result is HelloTimeout.
//
// A connection whose read deadline cannot be set or cleared is closed or
// broken. It is reported as HelloNotTLS, the class of a client that went away
// during the peek; when the deadline cannot be set, nothing is read.
//
// Memory: while it runs, one peek holds the recording, at most PeekLimit
// bytes, and the buffers of the TLS stack, which hold the same bytes again:
// its record buffer, its handshake buffer and the parsed hello. A client that
// sends a hello of the largest size therefore costs about four times
// PeekLimit, 264 KiB, for the time of the peek; an ordinary hello of a
// kilobyte or two costs a few kilobytes. The listener's peek slots
// (max_peeks) times that figure bounds what all peeks of a listener hold.
//
// Peek keeps no reference to conn: the recorder is dropped and the relay runs
// on the raw connection (F-G5).
func Peek(conn net.Conn, deadline time.Time) (res PeekResult) {
	if deadline.IsZero() {
		return PeekResult{Kind: HelloTimeout}
	}
	if err := conn.SetReadDeadline(deadline); err != nil {
		return PeekResult{Kind: HelloNotTLS}
	}
	rec := &peekRecorder{conn: conn}
	// Deferred, so the deadline is cleared on every path (design 6.3), a
	// panic of the TLS stack included.
	defer func() {
		if err := conn.SetReadDeadline(time.Time{}); err != nil {
			res = PeekResult{Kind: HelloNotTLS, Recorded: rec.data}
		}
	}()
	var (
		name  string
		hello bool
	)
	cfg := &tls.Config{
		GetConfigForClient: func(info *tls.ClientHelloInfo) (*tls.Config, error) {
			name, hello = info.ServerName, true
			return nil, peekStopped
		},
	}
	// The handshake cannot succeed: it ends in peekStopped, in a read error
	// or in a parse error. Its error text can quote client bytes (a record
	// version, a length), so it is dropped; the outcome is read from what the
	// callback and the recorder saw.
	_ = tls.Server(rec, cfg).Handshake()

	res = PeekResult{Kind: HelloNotTLS, Recorded: rec.data}
	switch {
	case hello && name != "":
		res.Kind, res.ServerName = HelloSNI, name
	case hello:
		res.Kind = HelloNoSNI
	case rec.timedOut:
		res.Kind = HelloTimeout
	}
	return res
}

// peekFault is the error type of the peek's own refusals. The values are
// constants, so the package holds no error variable.
type peekFault string

func (f peekFault) Error() string { return string(f) }

// peekStopped is the sentinel the GetConfigForClient callback returns to end
// the handshake once the ClientHello is parsed (F-G6).
const peekStopped peekFault = "sni peek: client hello read, handshake stopped before any server write"

// peekNoWrite is what every Write of the recording connection returns.
const peekNoWrite peekFault = "sni peek: the recording connection never writes to the client"

// peekTooLarge ends a peek that has recorded PeekLimit bytes and is asked
// for more.
const peekTooLarge peekFault = "sni peek: 66 KiB read without a complete client hello"

// peekRecorder is the recording connection of design 6.3. It hands the TLS
// stack the client's bytes and keeps a copy of each; it never writes, never
// closes and never moves a deadline, so the TLS stack can do nothing to the
// client connection but read it.
//
// Reads are bounded by construction: every read that returns no error
// records at least one byte, the record never exceeds PeekLimit, and the
// first error is final. So one peek makes at most PeekLimit + 1 reads of the
// client connection, whatever the TLS stack asks for.
type peekRecorder struct {
	conn net.Conn

	// data is every byte read so far.
	data []byte

	// err is the first read error; every later read returns it without
	// touching the connection.
	err error

	// timedOut reports whether err is the deadline of the peek.
	timedOut bool
}

// Read reads from the client connection, into no more room than PeekLimit
// leaves, and records what it read.
func (r *peekRecorder) Read(p []byte) (int, error) {
	if r.err != nil {
		return 0, r.err
	}
	room := PeekLimit - len(r.data)
	if room <= 0 {
		r.err = peekTooLarge
		return 0, r.err
	}
	if len(p) > room {
		p = p[:room]
	}
	n, err := r.conn.Read(p)
	r.data = append(r.data, p[:n]...)
	if err == nil && n == 0 {
		// A read that makes no progress would let the TLS stack spin.
		err = io.ErrNoProgress
	}
	if err != nil {
		r.err = err
		var ne net.Error
		r.timedOut = errors.As(err, &ne) && ne.Timeout()
	}
	return n, err
}

// Write always fails, so the TLS stack cannot send an alert or anything else
// to the client (design 6.3).
func (r *peekRecorder) Write([]byte) (int, error) { return 0, peekNoWrite }

// Close does nothing: the connection belongs to the caller, which relays or
// resets it.
func (r *peekRecorder) Close() error { return nil }

// LocalAddr returns the local address of the client connection.
func (r *peekRecorder) LocalAddr() net.Addr { return r.conn.LocalAddr() }

// RemoteAddr returns the remote address of the client connection.
func (r *peekRecorder) RemoteAddr() net.Addr { return r.conn.RemoteAddr() }

// SetDeadline does nothing: the peek has one absolute deadline, which Peek
// sets on the connection itself (design 6.3).
func (r *peekRecorder) SetDeadline(time.Time) error { return nil }

// SetReadDeadline does nothing; see SetDeadline.
func (r *peekRecorder) SetReadDeadline(time.Time) error { return nil }

// SetWriteDeadline does nothing; see SetDeadline.
func (r *peekRecorder) SetWriteDeadline(time.Time) error { return nil }
