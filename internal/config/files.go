package config

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/hafio/solace-proxy/internal/secret"
)

// Reader is the file access of ResolveFiles, injected so that tests (and the
// reload watcher) need no real file system. Secret reads a credential file
// through internal/secret; File reads a CA bundle.
type Reader struct {
	Secret func(path string) (secret.Secret, error)
	File   func(path string) ([]byte, error)
}

// OSReader reads the real file system.
func OSReader() Reader {
	return Reader{Secret: secret.LoadFile, File: ReadFile}
}

// fileOps is the file system access of readBounded, injected so that the
// refusals a real file system cannot always produce (a pipe, a file that
// grows) are tested on every operating system.
type fileOps struct {
	stat func(path string) (fs.FileInfo, error)
	open func(path string) (io.ReadCloser, error)
}

func osFileOps() fileOps {
	return fileOps{
		stat: os.Stat,
		open: func(path string) (io.ReadCloser, error) { return os.Open(path) },
	}
}

// ReadFile reads a file of at most MaxFileSize bytes: the config file and the
// CA bundle. It is the one reader of them, used by check-config, run and
// reload, so that the size rule holds before the file is in memory. The file
// must be a regular file (checked with Stat before it is opened, so a FIFO or
// a device cannot block the read), and the read itself stops one byte past the
// limit, so a file that grows or reports no size cannot fill the memory.
func ReadFile(path string) ([]byte, error) {
	return readBounded(osFileOps(), path)
}

func readBounded(ops fileOps, path string) ([]byte, error) {
	info, err := ops.stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("is not a regular file; name the file itself, not a directory, a pipe or a device")
	}
	if info.Size() > MaxFileSize {
		return nil, errTooLarge
	}
	f, err := ops.open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, MaxFileSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxFileSize {
		return nil, errTooLarge
	}
	return data, nil
}

var errTooLarge = errors.New("is larger than 1 MiB; check that the path names the right file")

// NamedFile is a file that a config references: the key that names it, which
// is what a log line says, and the path.
type NamedFile struct {
	Key  string
	Path string
}

// ReferencedFiles lists the files the config references besides itself, in a
// fixed order: the SEMP user name file, the password file and, when set, the
// CA file. The reload watcher hashes them with the config file (design 7).
func ReferencedFiles(cfg *Config) []NamedFile {
	semp := cfg.Probes.Semp
	out := []NamedFile{
		{"probes.semp.username_file", semp.UsernameFile},
		{"probes.semp.password_file", semp.PasswordFile},
	}
	if ca := semp.TLS.CAFile; ca != "" {
		out = append(out, NamedFile{"probes.tls.ca_file", ca})
	}
	return out
}

// Files is what ResolveFiles reads: the SEMP credentials, and the CA bundle
// when probes.tls.ca_file is set (CA is its raw content, CAPool the parsed
// pool; both nil otherwise).
type Files struct {
	Username secret.Secret
	Password secret.Secret
	CA       []byte
	CAPool   *x509.CertPool
}

// ResolveFiles reads the credential files and the CA file the config names.
// A file that cannot be read is a systemic misconfiguration: the error names
// the key and the path, never the content, and every file is tried so that
// the operator sees every problem at once.
func ResolveFiles(cfg *Config, rd Reader) (*Files, error) {
	var f Files
	var errs []error
	semp := cfg.Probes.Semp
	var err error
	if f.Username, err = rd.Secret(semp.UsernameFile); err != nil {
		errs = append(errs, fmt.Errorf("config: probes.semp.username_file: %w", err))
	}
	if f.Password, err = rd.Secret(semp.PasswordFile); err != nil {
		errs = append(errs, fmt.Errorf("config: probes.semp.password_file: %w", err))
	}
	if ca := semp.TLS.CAFile; ca != "" {
		if err = f.readCA(rd, ca); err != nil {
			errs = append(errs, fmt.Errorf("config: probes.tls.ca_file %q: %w", ca, err))
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return &f, nil
}

func (f *Files) readCA(rd Reader, path string) error {
	pem, err := rd.File(path)
	if err != nil {
		return fmt.Errorf("cannot be read: %w; check that the file exists and is readable by the proxy user", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return errors.New("holds no PEM certificate; name a PEM bundle of CA certificates")
	}
	f.CA, f.CAPool = pem, pool
	return nil
}

// Hash is the SHA-256, in hex, over the bytes of the config file and nothing
// else (design 7 and 9): /status shows it, so no credential or CA file content
// may go into it -- a hash over known config bytes plus a short password could
// be guessed offline. A reload re-reads every file it names anyway, and the
// prober hashes the credential files itself (design 4.1).
func Hash(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
