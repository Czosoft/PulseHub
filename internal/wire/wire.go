package wire

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/http"
	"time"
)

const Name = "pulsehub.internal"

type Config struct {
	Endpoint, CA, Cert, Key string
}

type Metrics struct {
	OS                string
	CPU, Memory, Disk float64
	Uptime            int64
}

func (c Config) Client() (*http.Client, error) {
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(c.CA)) {
		return nil, errors.New("invalid hub CA")
	}
	cert, err := tls.X509KeyPair([]byte(c.Cert), []byte(c.Key))
	if err != nil {
		return nil, err
	}
	return &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport:     &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: roots, ServerName: Name, Certificates: []tls.Certificate{cert}}},
	}, nil
}
