package probe

import (
	"crypto/sha256"
	"fmt"
	"sync"

	"github.com/hafio/solace-proxy/internal/secret"
)

// credHash is the SHA-256 of the username and of the password, in that
// order. The auth backoff compares it at each tick to notice a changed
// credential file without a reload (R6, E22). It is a hash: the content
// never reaches a log line.
type credHash [2][sha256.Size]byte

// credStore holds the SEMP credentials read through internal/secret. Both
// files are read at load and reload by the caller of newCredStore, and again
// at once on a rejection (R6).
type credStore struct {
	load     func(string) (secret.Secret, error)
	userFile string
	passFile string

	mu   sync.Mutex
	user secret.Secret
	pass secret.Secret
	hash credHash // of the credentials in force
}

// newCredStore reads both files. A file that cannot be read is a systemic
// misconfiguration and fails the whole load (design principle 6); the error
// names the path and the reason, never the content.
func newCredStore(load func(string) (secret.Secret, error), userFile, passFile string) (*credStore, error) {
	c := &credStore{load: load, userFile: userFile, passFile: passFile}
	if _, err := c.reload(); err != nil {
		return nil, err
	}
	return c, nil
}

// get returns the credentials in force and their hash, as one reading.
func (c *credStore) get() (user, pass secret.Secret, h credHash) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.user, c.pass, c.hash
}

// read loads both files without storing them.
func (c *credStore) read() (user, pass secret.Secret, h credHash, err error) {
	user, err = c.load(c.userFile)
	if err != nil {
		return user, pass, h, fmt.Errorf("probe: read probes.semp.username_file: %w", err)
	}
	pass, err = c.load(c.passFile)
	if err != nil {
		return user, pass, h, fmt.Errorf("probe: read probes.semp.password_file: %w", err)
	}
	// Reveal is called here only to hash: the content goes nowhere else.
	h[0] = sha256.Sum256([]byte(user.Reveal()))
	h[1] = sha256.Sum256([]byte(pass.Reveal()))
	return user, pass, h, nil
}

// reload reads both files and, when both are good, makes them the
// credentials in force. It returns their hash.
func (c *credStore) reload() (credHash, error) {
	u, p, h, err := c.read()
	if err != nil {
		return h, err
	}
	c.mu.Lock()
	c.user, c.pass, c.hash = u, p, h
	c.mu.Unlock()
	return h, nil
}

// current returns the hash of the credentials in force.
func (c *credStore) current() credHash {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hash
}
