package wire

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/http"
	"sort"
	"strings"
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
	Volumes           []Volume `json:",omitempty"`
	SystemDrive       string   `json:",omitempty"`
}

// Capacities are bytes available to the reporting account.
type Volume struct {
	Path             string
	Total, Available uint64
}

const MaxVolumes = 64
const MaxPathBytes = 512

func (v Volume) Usage() float64 {
	return 100 * float64(v.Total-v.Available) / float64(v.Total)
}

// Keep the scalar for old reports and the existing hourly trend.
func (m *Metrics) SummarizeVolumes() error {
	if drive := m.SystemDrive; drive != "" && (m.OS != "windows" || len(drive) != 2 || drive[0] < 'A' || drive[0] > 'Z' || drive[1] != ':') {
		return errors.New("invalid system drive")
	}
	if len(m.Volumes) == 0 {
		return nil
	}
	seen := make(map[string]bool)
	for _, v := range m.Volumes {
		if v.Total == 0 || v.Available > v.Total || len(v.Path) == 0 || len(v.Path) > MaxPathBytes ||
			strings.ContainsAny(v.Path, "\x00\r\n\t") || seen[v.Path] {
			return errors.New("invalid volume")
		}
		seen[v.Path] = true
	}
	sort.Slice(m.Volumes, func(i, j int) bool {
		a, b := m.Volumes[i], m.Volumes[j]
		if a.Usage() == b.Usage() {
			return a.Path < b.Path
		}
		return a.Usage() > b.Usage()
	})
	m.Disk = m.Volumes[0].Usage()
	return nil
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
