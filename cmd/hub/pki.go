package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"pulsehub/internal/wire"
	"time"
)

func random(n int) string {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}

type pair struct{ Cert, Key string }

func (p pair) issue(id string, usage x509.ExtKeyUsage) (pair, error) {
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		return pair{}, e
	}
	serial, _ := new(big.Int).SetString(random(16), 16)
	now := time.Now()
	t := &x509.Certificate{Subject: pkix.Name{CommonName: id}, SerialNumber: serial, NotBefore: now.Add(-10 * time.Minute), NotAfter: now.AddDate(2, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature}
	parent := t
	signer := priv
	if p.Cert == "" {
		t.IsCA = true
		t.BasicConstraintsValid = true
		t.KeyUsage |= x509.KeyUsageCertSign
		t.NotAfter = now.AddDate(10, 0, 0)
	} else {
		ca, err := tls.X509KeyPair([]byte(p.Cert), []byte(p.Key))
		if err != nil {
			return pair{}, err
		}
		parent, e = x509.ParseCertificate(ca.Certificate[0])
		if e != nil {
			return pair{}, e
		}
		signer = ca.PrivateKey.(ed25519.PrivateKey)
		t.ExtKeyUsage = []x509.ExtKeyUsage{usage}
		if usage == x509.ExtKeyUsageServerAuth {
			t.DNSNames = []string{wire.Name}
		}
	}
	der, e := x509.CreateCertificate(rand.Reader, t, parent, pub, signer)
	if e != nil {
		return pair{}, e
	}
	key, e := x509.MarshalPKCS8PrivateKey(priv)
	if e != nil {
		return pair{}, e
	}
	return pair{string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}))}, nil
}
func (p pair) serverTLS() (*tls.Config, error) {
	leaf, e := p.issue(wire.Name, x509.ExtKeyUsageServerAuth)
	if e != nil {
		return nil, e
	}
	cert, e := tls.X509KeyPair([]byte(leaf.Cert), []byte(leaf.Key))
	if e != nil {
		return nil, e
	}
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM([]byte(p.Cert))
	return &tls.Config{MinVersion: tls.VersionTLS13, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: pool, Certificates: []tls.Certificate{cert}}, nil
}
func save(path string, data any) error {
	b, e := json.Marshal(data)
	if e != nil {
		return e
	}
	tmp, e := os.CreateTemp(filepath.Dir(path), ".saving*")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	_, e = tmp.Write(b)
	if e == nil {
		e = tmp.Sync()
	}
	ce := tmp.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(tmp.Name(), path)
}
