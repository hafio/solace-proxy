package config

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"os"

	"github.com/hafio/solace-proxy/internal/secret"
)

// maxCAFile is the largest CA bundle ResolveFiles reads: 1 MiB.
const maxCAFile = 1 << 20

// Reader is the file access of ResolveFiles, injected so that tests (and the
// reload watcher) need no real file system. Secret reads a credential file
// through internal/secret; File reads a CA bundle.
type Reader struct {
	Secret func(path string) (secret.Secret, error)
	File   func(path string) ([]byte, error)
}

// OSReader reads the real file system.
func OSReader() Reader {
	return Reader{Secret: secret.LoadFile, File: readCAFile}
}

// readCAFile reads a regular file of at most maxCAFile bytes.
func readCAFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err == nil && !info.Mode().IsRegular() {
		err = errors.New("is not a regular file")
	}
	if err == nil && info.Size() > maxCAFile {
		err = errors.New("is larger than 1 MiB")
	}
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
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
