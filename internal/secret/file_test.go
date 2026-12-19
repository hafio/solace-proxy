package secret

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"
	"unicode"
)

const marker = "S3CR3T-MARKER"

func writeFile(t *testing.T, name string, data string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return p
}

func TestLoadFileAccepts(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{"plain", marker, marker},
		{"one LF", marker + "\n", marker},
		{"one CRLF", marker + "\r\n", marker},
		{"inner space kept", "pass " + marker + "\n", "pass " + marker},
		{"outer spaces kept", " " + marker + " \n", " " + marker + " "},
		{"non-ASCII text", marker + "\u00e9\n", marker + "\u00e9"},
		{"non-ASCII letters", "p\u00e4ssw\u00f6rd\n", "p\u00e4ssw\u00f6rd"},
		{"exactly 4096 bytes", strings.Repeat("a", MaxFileSize), strings.Repeat("a", MaxFileSize)},
		{"4095 bytes and a newline", strings.Repeat("a", MaxFileSize-1) + "\n", strings.Repeat("a", MaxFileSize-1)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, err := LoadFile(writeFile(t, "secret", tc.data))
			if err != nil {
				t.Fatalf("LoadFile: %v", err)
			}
			if s.Reveal() != tc.want {
				t.Errorf("Reveal = %q, want %q", s.Reveal(), tc.want)
			}
		})
	}
}

func TestLoadFileRefuses(t *testing.T) {
	tests := []struct {
		name   string
		data   string
		reason string
	}{
		{"empty", "", "is empty"},
		{"only LF", "\n", "is empty"},
		{"only CRLF", "\r\n", "is empty"},
		{"two trailing LF", marker + "\n\n", "control character"},
		{"two trailing CRLF", marker + "\r\n\r\n", "control character"},
		{"LF then CR", marker + "\n\r", "control character"},
		{"embedded LF", marker + "\n" + marker, "control character"},
		{"embedded CR", marker + "\r" + marker, "control character"},
		{"NUL", marker + "\x00", "control character"},
		{"tab", marker + "\t" + marker, "control character"},
		{"escape", marker + "\x1b[0m", "control character"},
		{"DEL", marker + "\x7f", "control character"},
		{"C1 control", marker + "\u0085" + marker, "control character"},
		{"invalid UTF-8", marker + "\xff" + marker, "invalid byte sequence"},
		{"byte-order mark", "\ufeff" + marker + "\n", "invisible character"},
		{"zero width space", marker + "\u200b\n", "invisible character"},
		{"bidi override", marker + "\u202e" + marker, "invisible character"},
		{"line separator", marker + "\u2028" + marker + "\n", "invisible character"},
		{"paragraph separator", marker + "\u2029" + marker + "\n", "invisible character"},
		{"one byte over the cap", strings.Repeat("a", MaxFileSize+1), "larger than 4096"},
		{"cap plus newline", strings.Repeat("a", MaxFileSize) + "\n", "larger than 4096"},
		{"far over the cap", strings.Repeat(marker, 100000), "larger than 4096"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := writeFile(t, "secret", tc.data)
			s, err := LoadFile(p)
			if err == nil {
				t.Fatalf("LoadFile accepted %q", tc.data)
			}
			if !s.IsZero() {
				t.Error("a refused load returned content")
			}
			var se *Error
			if !errors.As(err, &se) {
				t.Fatalf("error %T is not *Error", err)
			}
			if se.Path != p || !strings.Contains(se.Reason, tc.reason) || se.Hint == "" {
				t.Errorf("error = %+v, want path %q, reason containing %q and a hint", se, p, tc.reason)
			}
			noContent(t, err)
			if quoted := fmt.Sprintf("%+q", p); !strings.Contains(err.Error(), quoted) {
				t.Errorf("error %q does not name the path %s", err, quoted)
			}
		})
	}
}

func TestLoadFileMissing(t *testing.T) {
	p := filepath.Join(t.TempDir(), "nope")
	_, err := LoadFile(p)
	if err == nil {
		t.Fatal("LoadFile accepted a missing file")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("error does not unwrap to fs.ErrNotExist: %v", err)
	}
	var se *Error
	if !errors.As(err, &se) || !strings.Contains(se.Reason, "cannot be opened") {
		t.Errorf("error = %v, want a cannot-be-opened reason", err)
	}
	if !strings.Contains(err.Error(), "check that the file exists") {
		t.Errorf("error %q has no next step", err)
	}
}

func TestLoadFileNotRegular(t *testing.T) {
	dir := t.TempDir()
	_, err := LoadFile(dir)
	var se *Error
	if !errors.As(err, &se) || !strings.Contains(se.Reason, "not a regular file") {
		t.Errorf("directory: error = %v, want not a regular file", err)
	}
}

func TestLoadFileNoPath(t *testing.T) {
	_, err := LoadFile("")
	var se *Error
	if !errors.As(err, &se) || !strings.Contains(se.Reason, "no path") {
		t.Errorf("empty path: error = %v, want no path given", err)
	}
}

func TestReadSecretReadError(t *testing.T) {
	boom := errors.New("boom")
	_, err := readSecret("/x/secret", iotest.ErrReader(boom))
	var se *Error
	if !errors.As(err, &se) || !strings.Contains(se.Reason, "cannot be read: boom") {
		t.Fatalf("error = %v, want a cannot-be-read reason", err)
	}
	if !errors.Is(err, boom) {
		t.Error("error does not unwrap to the read error")
	}
}

func TestReadSecretOversizeStream(t *testing.T) {
	// A source that grows after the size check: only cap+1 bytes are read.
	r := strings.NewReader(strings.Repeat("a", MaxFileSize*4))
	_, err := readSecret("/x/secret", r)
	var se *Error
	if !errors.As(err, &se) || !strings.Contains(se.Reason, "larger than 4096") {
		t.Fatalf("error = %v, want oversize", err)
	}
	if rest := r.Len(); rest != MaxFileSize*4-(MaxFileSize+1) {
		t.Errorf("reader has %d bytes left, want it read only up to the cap plus one byte", rest)
	}
}

func TestErrorFormat(t *testing.T) {
	e := &Error{Path: "/run/secrets/p", Reason: "is empty", Hint: "write it"}
	if got, want := e.Error(), `secret file "/run/secrets/p": is empty; write it`; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	e = &Error{Path: "/p\n", Reason: "is empty"}
	if got, want := e.Error(), `secret file "/p\n": is empty`; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if e.Unwrap() != nil {
		t.Error("Unwrap of an error without a cause is not nil")
	}
}

func TestOSReason(t *testing.T) {
	if got := osReason(errors.New("plain")); got != "plain" {
		t.Errorf("osReason(plain) = %q", got)
	}
	pe := &fs.PathError{Op: "open", Path: "/x", Err: errors.New("denied")}
	if got := osReason(pe); got != "denied" {
		t.Errorf("osReason(path error) = %q, want the bare reason", got)
	}
}

func noContent(t *testing.T, err error) {
	t.Helper()
	for _, s := range []string{err.Error(), strings.ToLower(err.Error())} {
		if strings.Contains(s, marker) || strings.Contains(s, strings.ToLower(marker)) {
			t.Errorf("error leaked the content: %q", s)
		}
	}
}

func TestLoadFileMessagesHaveNoPositionOrLength(t *testing.T) {
	for _, data := range []string{"abcdef\x00", "abcdef\xff", "\ufeffabcdef", "abcdef\u200b"} {
		_, err := LoadFile(writeFile(t, "secret", data))
		var se *Error
		if !errors.As(err, &se) {
			t.Fatalf("content %q: error = %v, want *Error", data, err)
		}
		for _, r := range se.Reason + se.Hint {
			if unicode.IsDigit(r) {
				t.Errorf("content %q: message %q reveals a number", data, se.Reason+"; "+se.Hint)
				break
			}
		}
	}
}

func TestLoadFileRelativePath(t *testing.T) {
	paths := []string{"secret.txt", "./secret.txt", "dir/secret.txt"}
	if runtime.GOOS != "windows" {
		paths = append(paths, "C:/x")
	}
	for _, p := range paths {
		_, err := LoadFile(p)
		var se *Error
		if !errors.As(err, &se) || !strings.Contains(se.Reason, "not an absolute path") || se.Hint == "" {
			t.Errorf("LoadFile(%q) error = %v, want a not-absolute error with a hint", p, err)
		}
	}
}

func TestLoadOpened(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a")
	b := filepath.Join(dir, "b")
	for _, p := range []string{a, b} {
		if err := os.WriteFile(p, []byte("x\n"), 0o600); err != nil {
			t.Fatalf("write fixture: %v", err)
		}
	}
	infoA, err := os.Stat(a)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if s, err := loadOpened(a, infoA); err != nil || s.Reveal() != "x" {
		t.Errorf("loadOpened(same file) = %q, %v", s.Reveal(), err)
	}
	_, err = loadOpened(b, infoA)
	var se *Error
	if !errors.As(err, &se) || !strings.Contains(se.Reason, "replaced") || se.Hint == "" {
		t.Errorf("loadOpened(other file) error = %v, want a replaced error", err)
	}
	_, err = loadOpened(filepath.Join(dir, "gone"), infoA)
	if !errors.As(err, &se) || !errors.Is(err, fs.ErrNotExist) || !strings.Contains(se.Reason, "cannot be opened") {
		t.Errorf("loadOpened(missing) error = %v, want a cannot-be-opened error", err)
	}
}
