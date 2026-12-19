package fakebroker

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/testkit"
)

func TestSelfSignedCert(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	cert, pemBytes, err := SelfSignedCert(clock, "127.0.0.1", "broker-a1.example.internal")
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(leaf.IPAddresses) != 1 || len(leaf.DNSNames) != 1 || leaf.DNSNames[0] != "broker-a1.example.internal" {
		t.Errorf("names: %v %v", leaf.IPAddresses, leaf.DNSNames)
	}
	if !leaf.NotBefore.Before(clock.Now()) || !leaf.NotAfter.After(clock.Now().Add(24*time.Hour)) {
		t.Errorf("validity %v to %v", leaf.NotBefore, leaf.NotAfter)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pemBytes) {
		t.Fatal("the PEM does not parse")
	}
}

func TestNodeServesTLS(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	cert, pemBytes, err := SelfSignedCert(clock, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	n := New(clock, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})
	n.Update(func(s *Script) { s.Auth.Required = false })
	l := testkit.Listen(t)
	if err := n.Start(l); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = n.Close() })
	url := "https://" + testkit.Addr(l) + "/SEMP"

	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(pemBytes)
	// The fake clock stands in for the validity check of the client too.
	trusting := &http.Client{Timeout: testkit.Wait, Transport: &http.Transport{
		DisableKeepAlives: true,
		TLSClientConfig:   &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12, Time: clock.Now},
	}}
	resp, err := trusting.Post(url, "text/xml", strings.NewReader(testP1))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 200 || n.Counts().Redundancy != 1 {
		t.Errorf("status %d, counts %+v", resp.StatusCode, n.Counts())
	}

	strict := &http.Client{Timeout: testkit.Wait, Transport: &http.Transport{
		DisableKeepAlives: true,
		TLSClientConfig:   &tls.Config{MinVersion: tls.VersionTLS12},
	}}
	if _, err := strict.Post(url, "text/xml", strings.NewReader(testP1)); err == nil {
		t.Error("a client without the CA accepted the certificate")
	}
}
