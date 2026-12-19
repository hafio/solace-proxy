package secret

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxFileSize is the largest secret file LoadFile reads: 4 KiB.
const MaxFileSize = 4096

// Error is the error of LoadFile. It names the file and what is wrong with
// it, never the content. Err, when set, is the underlying file system
// error (it holds the path and the operating system's reason, no content)
// and is reachable with errors.Is and errors.As.
type Error struct {
	// Path is the file that was read.
	Path string
	// Reason says what is wrong with the file.
	Reason string
	// Hint says what to check next.
	Hint string
	// Err is the underlying error, if any.
	Err error
}

// Error returns: secret file "<path>": <reason>; <hint>.
func (e *Error) Error() string {
	s := fmt.Sprintf("secret file %+q: %s", e.Path, e.Reason)
	if e.Hint != "" {
		s += "; " + e.Hint
	}
	return s
}

// Unwrap returns the underlying file system error.
func (e *Error) Unwrap() error { return e.Err }

// LoadFile reads a secret from a file. The path must be absolute on the
// running operating system. The file must be a regular file (checked with
// Stat before it is opened, so a FIFO or a device cannot block the load) of
// at most 4096 bytes (a larger one is refused without being read). Exactly
// one trailing newline ("\n" or "\r\n") is removed; the remaining content
// must be non-empty and free of control characters, invalid UTF-8 and
// invisible characters (Unicode Cf, Zl, Zp), so a second trailing newline,
// an embedded newline, a NUL or a byte-order mark is refused.
// Nothing else is trimmed or altered. The content never appears in an
// error.
func LoadFile(path string) (Secret, error) {
	fail := func(reason, hint string, err error) (Secret, error) {
		return Secret{}, &Error{Path: path, Reason: reason, Hint: hint, Err: err}
	}
	if path == "" {
		return fail("no path given", "set the file key in the config to the path of the secret file", nil)
	}
	if !filepath.IsAbs(path) {
		return fail("is not an absolute path on this operating system", "write the full path of the file in the form this operating system uses, for example /run/secrets/semp-password on Linux", nil)
	}
	// Stat before Open: opening a FIFO or a device can block for ever.
	before, err := os.Stat(path)
	if err != nil {
		return fail("cannot be opened: "+osReason(err), "check that the file exists, is mounted at that path and is readable by the proxy user", err)
	}
	if !before.Mode().IsRegular() {
		return fail("is not a regular file", "name the file itself, not a directory, a pipe or a device", nil)
	}
	return loadOpened(path, before)
}

// loadOpened opens path, checks that it is still the file that was
// inspected (before) and reads it.
func loadOpened(path string, before os.FileInfo) (Secret, error) {
	fail := func(reason, hint string, err error) (Secret, error) {
		return Secret{}, &Error{Path: path, Reason: reason, Hint: hint, Err: err}
	}
	f, err := os.Open(path)
	if err != nil {
		return fail("cannot be opened: "+osReason(err), "check that the file exists, is mounted at that path and is readable by the proxy user", err)
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return fail("cannot be inspected: "+osReason(err), "check the file and its permissions", err)
	}
	if !os.SameFile(before, info) {
		return fail("was replaced while it was being opened", "check what writes to that path; retry once it is stable", nil)
	}
	if info.Size() > MaxFileSize {
		return fail("is larger than 4096 bytes", "a credential is a short line; check that the path names the right file", nil)
	}
	return readSecret(path, f)
}

// readSecret reads at most MaxFileSize bytes from r and applies the content
// rules of LoadFile. path is only used in errors.
func readSecret(path string, r io.Reader) (Secret, error) {
	fail := func(reason, hint string, err error) (Secret, error) {
		return Secret{}, &Error{Path: path, Reason: reason, Hint: hint, Err: err}
	}
	data, err := io.ReadAll(io.LimitReader(r, MaxFileSize+1))
	if err != nil {
		return fail("cannot be read: "+osReason(err), "check the file and its permissions", err)
	}
	if len(data) > MaxFileSize {
		return fail("is larger than 4096 bytes", "a credential is a short line; check that the path names the right file", nil)
	}
	content := string(data)
	if strings.HasSuffix(content, "\r\n") {
		content = content[:len(content)-2]
	} else if strings.HasSuffix(content, "\n") {
		content = content[:len(content)-1]
	}
	if content == "" {
		return fail("is empty", "write the credential into the file, on one line", nil)
	}
	switch badContent(content) {
	case badControl:
		return fail("contains a control character or an invalid byte sequence",
			"keep the credential on one line with one trailing newline at most, and no control characters", nil)
	case badInvisible:
		return fail("contains an invisible character (for example a byte-order mark)",
			"retype the credential in a plain text editor, without a byte-order mark or hidden characters", nil)
	}
	return New(content), nil
}

// osReason returns the operating system's reason of a file error (for
// example "no such file or directory"), without the path.
func osReason(err error) string {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err.Error()
	}
	return err.Error()
}

const (
	badNone = iota
	badControl
	badInvisible
)

// badContent classifies the first offending character of s: a control
// character or an invalid UTF-8 sequence, or an invisible one (Unicode
// categories Cf, Zl and Zp: byte-order mark, zero-width and bidi characters,
// line and paragraph separators). It reports neither position nor content.
func badContent(s string) int {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1, unicode.IsControl(r):
			return badControl
		case unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp):
			return badInvisible
		}
		i += size
	}
	return badNone
}
