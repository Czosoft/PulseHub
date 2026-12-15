package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

// The browser certificate is independent of the private CA used by agents.
func dashboardCert(dir, host string) (tls.Certificate, error) {
	var saved pair
	var zero tls.Certificate
	path := filepath.Join(dir, "dashboard.json")
	data, e := os.ReadFile(path)
	if e == nil {
		if e = json.Unmarshal(data, &saved); e != nil {
			return zero, e
		}
		c, e := tls.X509KeyPair([]byte(saved.Cert), []byte(saved.Key))
		if e != nil {
			return zero, e
		}
		leaf, e := x509.ParseCertificate(c.Certificate[0])
		if e != nil {
			return zero, e
		}
		if leaf.VerifyHostname(host) == nil && time.Until(leaf.NotAfter) > 24*time.Hour {
			return c, nil
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return zero, e
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return zero, fmt.Errorf("admin IP required")
	}
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		return zero, e
	}
	serial, _ := new(big.Int).SetString(random(16), 16)
	now := time.Now()
	cert := &x509.Certificate{Subject: pkix.Name{CommonName: "PulseHub " + host}, SerialNumber: serial, NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(1, 0, 0), IPAddresses: []net.IP{ip}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, e := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if e != nil {
		return zero, e
	}
	raw, e := x509.MarshalPKCS8PrivateKey(key)
	if e != nil {
		return zero, e
	}
	saved = pair{string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: raw}))}
	if e = save(path, saved); e != nil {
		return zero, e
	}
	return tls.X509KeyPair([]byte(saved.Cert), []byte(saved.Key))
}
func dashboardFingerprint(dir string) error {
	var saved pair
	b, e := os.ReadFile(filepath.Join(dir, "dashboard.json"))
	if e != nil {
		return e
	}
	if e = json.Unmarshal(b, &saved); e != nil {
		return e
	}
	block, _ := pem.Decode([]byte(saved.Cert))
	if block == nil {
		return fmt.Errorf("invalid certificate")
	}
	fmt.Printf("%X\n", sha256.Sum256(block.Bytes))
	return nil
}
