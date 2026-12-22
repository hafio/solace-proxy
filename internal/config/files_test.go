package config

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/secret"
)

func caPEM(t *testing.T) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

// fakeReader serves credentials and CA files from maps.
func fakeReader(secrets map[string]string, files map[string][]byte) Reader {
	return Reader{
		Secret: func(path string) (secret.Secret, error) {
			v, ok := secrets[path]
			if !ok {
				return secret.Secret{}, &secret.Error{Path: path, Reason: "cannot be opened: no such file or directory", Hint: "check the mount"}
			}
			return secret.New(v), nil
		},
		File: func(path string) ([]byte, error) {
			b, ok := files[path]
			if !ok {
				return nil, errors.New("open " + path + ": no such file or directory")
			}
			return b, nil
		},
	}
}

var goodSecrets = map[string]string{
	"/run/secrets/semp-username": "semp-user-9f3",
	"/run/secrets/semp-password": "hunter2-very-secret",
}

func TestResolveFilesReadsCredentialsAndCA(t *testing.T) {
	pemBytes := caPEM(t)
	cfg := mustParse(t, withProbes(t, baseHA, "tls:", "  ca_file: /etc/ssl/semp-ca.pem"))
	f, err := ResolveFiles(cfg, fakeReader(goodSecrets, map[string][]byte{"/etc/ssl/semp-ca.pem": pemBytes}))
	if err != nil {
		t.Fatal(err)
	}
	if f.Username.Reveal() != "semp-user-9f3" || f.Password.Reveal() != "hunter2-very-secret" {
		t.Fatal("credentials not read")
	}
	if f.CAPool == nil || string(f.CA) != string(pemBytes) {
		t.Fatalf("CA not read: pool %v", f.CAPool)
	}
	// Without a CA file there is no pool, and the system roots apply.
	f, err = ResolveFiles(mustParse(t, baseHA), fakeReader(goodSecrets, nil))
	if err != nil || f.CAPool != nil || f.CA != nil {
		t.Fatalf("no CA file: files %+v, err %v", f, err)
	}
}

func TestResolveFilesReportsEveryProblem(t *testing.T) {
	cfg := mustParse(t, withProbes(t, baseHA, "tls:", "  ca_file: /etc/ssl/missing.pem"))
	f, err := ResolveFiles(cfg, fakeReader(nil, nil))
	if f != nil || err == nil {
		t.Fatalf("files %+v, err %v", f, err)
	}
	for _, want := range []string{
		"config: probes.semp.username_file: secret file",
		"config: probes.semp.password_file: secret file",
		`config: probes.tls.ca_file "/etc/ssl/missing.pem": cannot be read`,
		"check that the file exists and is readable by the proxy user",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not hold %q:\n%v", want, err)
		}
	}
	var se *secret.Error
	if !errors.As(err, &se) {
		t.Fatal("the secret error is not reachable through the chain")
	}
	// One credential file fails alone.
	only := map[string]string{"/run/secrets/semp-username": "u"}
	if _, err := ResolveFiles(mustParse(t, baseHA), fakeReader(only, nil)); err == nil || strings.Contains(err.Error(), "username_file") ||
		!strings.Contains(err.Error(), "password_file") {
		t.Fatalf("err = %v, want the password file alone", err)
	}
}

func TestResolveFilesRefusesACAWithoutCertificates(t *testing.T) {
	cfg := mustParse(t, withProbes(t, baseHA, "tls:", "  ca_file: /etc/ssl/semp-ca.pem"))
	_, err := ResolveFiles(cfg, fakeReader(goodSecrets, map[string][]byte{"/etc/ssl/semp-ca.pem": []byte("not a certificate")}))
	if err == nil || !strings.Contains(err.Error(), "holds no PEM certificate") {
		t.Fatalf("err = %v", err)
	}
	// Neither the content of the CA file nor a credential is in the error.
	for _, content := range []string{"not a certificate", "semp-user-9f3", "hunter2-very-secret"} {
		if strings.Contains(err.Error(), content) {
			t.Errorf("the error holds %q: %v", content, err)
		}
	}
}

func TestOSReaderReadsRealFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	rd := OSReader()
	user, pass, ca := write("user", []byte("semp-user\n")), write("pass", []byte("s3cret\n")), write("ca.pem", caPEM(t))
	cfg := &Config{}
	cfg.Probes.Semp.UsernameFile, cfg.Probes.Semp.PasswordFile, cfg.Probes.Semp.TLS.CAFile = user, pass, ca
	f, err := ResolveFiles(cfg, rd)
	if err != nil || f.Username.Reveal() != "semp-user" || f.Password.Reveal() != "s3cret" || f.CAPool == nil {
		t.Fatalf("files %+v, err %v", f, err)
	}

	cfg.Probes.Semp.TLS.CAFile = filepath.Join(dir, "absent.pem")
	if _, err := ResolveFiles(cfg, rd); err == nil || !strings.Contains(err.Error(), "cannot be read") {
		t.Fatalf("a missing CA file: %v", err)
	}
	cfg.Probes.Semp.TLS.CAFile = dir
	if _, err := ResolveFiles(cfg, rd); err == nil || !strings.Contains(err.Error(), "is not a regular file") {
		t.Fatalf("a directory as CA file: %v", err)
	}
	cfg.Probes.Semp.TLS.CAFile = write("big.pem", make([]byte, MaxFileSize+1))
	if _, err := ResolveFiles(cfg, rd); err == nil || !strings.Contains(err.Error(), "larger than 1 MiB") {
		t.Fatalf("an oversized CA file: %v", err)
	}
}

func TestHash(t *testing.T) {
	raw := []byte(baseHA)
	base := Hash(raw)
	if len(base) != 64 || strings.Trim(base, "0123456789abcdef") != "" {
		t.Fatalf("hash %q is not 64 hex digits", base)
	}
	if Hash([]byte(baseHA)) != base {
		t.Fatal("equal bytes give a different hash")
	}
	if Hash([]byte(baseHA+"\n")) == base {
		t.Fatal("a changed byte does not change the hash")
	}
}

// fakeInfo is the FileInfo of a fake file system.
type fakeInfo struct {
	mode fs.FileMode
	size int64
}

func (fakeInfo) Name() string {
	return "f"
}

func (i fakeInfo) Size() int64 {
	return i.size
}

func (i fakeInfo) Mode() fs.FileMode {
	return i.mode
}

func (fakeInfo) ModTime() time.Time {
	return time.Time{}
}

func (i fakeInfo) IsDir() bool {
	return i.mode.IsDir()
}

func (fakeInfo) Sys() any {
	return nil
}

// fakeFile is an open file that counts what is read from it.
type fakeFile struct {
	r      io.Reader
	read   int
	closed bool
}

func (f *fakeFile) Read(p []byte) (int, error) {
	n, err := f.r.Read(p)
	f.read += n
	return n, err
}

func (f *fakeFile) Close() error {
	f.closed = true
	return nil
}

type failReader struct{}

func (failReader) Read([]byte) (int, error) {
	return 0, errors.New("input/output error")
}

// opsFor is a file system of one file: info and the file the open returns.
func opsFor(info fakeInfo, f *fakeFile) fileOps {
	return fileOps{
		stat: func(string) (fs.FileInfo, error) { return info, nil },
		open: func(string) (io.ReadCloser, error) { return f, nil },
	}
}

func TestReadBoundedRefusals(t *testing.T) {
	regular := fakeInfo{mode: 0o600}
	t.Run("stat fails", func(t *testing.T) {
		boom := errors.New("stat /x: no such file or directory")
		_, err := readBounded(fileOps{stat: func(string) (fs.FileInfo, error) { return nil, boom }}, "/x")
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v", err)
		}
	})
	for name, mode := range map[string]fs.FileMode{
		"a directory": fs.ModeDir | 0o755,
		"a pipe":      fs.ModeNamedPipe | 0o600,
		"a device":    fs.ModeDevice | fs.ModeCharDevice | 0o600,
	} {
		t.Run(name, func(t *testing.T) {
			ops := fileOps{
				stat: func(string) (fs.FileInfo, error) { return fakeInfo{mode: mode}, nil },
				open: func(string) (io.ReadCloser, error) { t.Fatal("a file that is not regular was opened"); return nil, nil },
			}
			_, err := readBounded(ops, "/x")
			if err == nil || !strings.Contains(err.Error(), "is not a regular file") {
				t.Fatalf("err = %v", err)
			}
		})
	}
	t.Run("too large by its size", func(t *testing.T) {
		ops := fileOps{
			stat: func(string) (fs.FileInfo, error) { return fakeInfo{mode: 0o600, size: MaxFileSize + 1}, nil },
			open: func(string) (io.ReadCloser, error) { t.Fatal("a file over the limit was opened"); return nil, nil },
		}
		if _, err := readBounded(ops, "/x"); err == nil || !strings.Contains(err.Error(), "is larger than 1 MiB") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("too large while reading", func(t *testing.T) {
		// A file that reports no size (or grows) is stopped by the limit of the
		// read, one byte past the bound, not read to its end.
		f := &fakeFile{r: bytes.NewReader(make([]byte, 4*MaxFileSize))}
		_, err := readBounded(opsFor(regular, f), "/x")
		if err == nil || !strings.Contains(err.Error(), "is larger than 1 MiB") {
			t.Fatalf("err = %v", err)
		}
		if f.read > MaxFileSize+1 {
			t.Fatalf("read %d bytes, want at most %d", f.read, MaxFileSize+1)
		}
		if !f.closed {
			t.Fatal("the file is not closed")
		}
	})
	t.Run("open fails", func(t *testing.T) {
		boom := errors.New("open /x: permission denied")
		ops := fileOps{
			stat: func(string) (fs.FileInfo, error) { return regular, nil },
			open: func(string) (io.ReadCloser, error) { return nil, boom },
		}
		if _, err := readBounded(ops, "/x"); !errors.Is(err, boom) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("read fails", func(t *testing.T) {
		f := &fakeFile{r: failReader{}}
		if _, err := readBounded(opsFor(regular, f), "/x"); err == nil || !strings.Contains(err.Error(), "input/output error") {
			t.Fatalf("err = %v", err)
		}
		if !f.closed {
			t.Fatal("the file is not closed")
		}
	})
	t.Run("exactly the limit", func(t *testing.T) {
		f := &fakeFile{r: bytes.NewReader(make([]byte, MaxFileSize))}
		data, err := readBounded(opsFor(fakeInfo{mode: 0o600, size: MaxFileSize}, f), "/x")
		if err != nil || len(data) != MaxFileSize || !f.closed {
			t.Fatalf("len %d, err %v, closed %v", len(data), err, f.closed)
		}
	})
}

func TestReadFileOnTheRealFileSystem(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("version: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if data, err := ReadFile(path); err != nil || string(data) != "version: 1\n" {
		t.Fatalf("data %q, err %v", data, err)
	}
	if _, err := ReadFile(filepath.Join(dir, "absent.yaml")); err == nil || !strings.Contains(err.Error(), "absent.yaml") {
		t.Fatalf("a missing file: %v", err)
	}
	if _, err := ReadFile(dir); err == nil || !strings.Contains(err.Error(), "is not a regular file") {
		t.Fatalf("a directory: %v", err)
	}
	big := filepath.Join(dir, "big.yaml")
	if err := os.WriteFile(big, make([]byte, MaxFileSize+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(big); err == nil || !strings.Contains(err.Error(), "is larger than 1 MiB") {
		t.Fatalf("a file over 1 MiB: %v", err)
	}
}

func TestReferencedFilesListsTheCredentialFilesAndTheCAWhenSet(t *testing.T) {
	cfg := mustParse(t, baseHA)
	got := ReferencedFiles(cfg)
	want := []NamedFile{
		{"probes.semp.username_file", "/run/secrets/semp-username"},
		{"probes.semp.password_file", "/run/secrets/semp-password"},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("ReferencedFiles = %v, want %v", got, want)
	}
	withCA := mustParse(t, withProbes(t, baseHA, "tls:", "  ca_file: /etc/ca.pem"))
	got = ReferencedFiles(withCA)
	if len(got) != 3 || got[2] != (NamedFile{"probes.tls.ca_file", "/etc/ca.pem"}) {
		t.Fatalf("ReferencedFiles with a CA = %v, want the CA file last", got)
	}
}
