package config

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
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

func TestResolveFilesReportsEveryProblemAndNoContent(t *testing.T) {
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
	if err == nil || !strings.Contains(err.Error(), "holds no PEM certificate") || strings.Contains(err.Error(), "not a certificate") {
		t.Fatalf("err = %v", err)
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
	cfg.Probes.Semp.TLS.CAFile = write("big.pem", make([]byte, maxCAFile+1))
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

func TestHashIgnoresCredentialAndCAContent(t *testing.T) {
	cfg := mustParse(t, withProbes(t, baseHA, "tls:", "  ca_file: /etc/ssl/semp-ca.pem"))
	before := Hash([]byte(baseHA))
	files := map[string][]byte{"/etc/ssl/semp-ca.pem": caPEM(t)}
	if _, err := ResolveFiles(cfg, fakeReader(goodSecrets, files)); err != nil {
		t.Fatal(err)
	}
	// Other credentials and another CA behind the same config file: same hash.
	other := map[string]string{"/run/secrets/semp-username": "u2", "/run/secrets/semp-password": "p2"}
	files["/etc/ssl/semp-ca.pem"] = caPEM(t)
	if _, err := ResolveFiles(cfg, fakeReader(other, files)); err != nil {
		t.Fatal(err)
	}
	if Hash([]byte(baseHA)) != before {
		t.Fatal("the hash changed with file content")
	}
}
