//go:build windows && serviceintegration

package main

import (
	"crypto/x509"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"pulsehub/internal/wire"
	"sync/atomic"
	"testing"
)

// Run only on a fresh Windows CI runner. The test installs a real service.
func TestWindowsServiceLifecycle(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("PULSEHUB_TEST_RUNNER") != "github-hosted" {
		t.Fatal("requires a disposable GitHub runner")
	}
	dir := t.TempDir()
	ca, err := (pair{}).issue("test", 0)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := ca.issue("test-agent", x509.ExtKeyUsageClientAuth)
	if err != nil {
		t.Fatal(err)
	}
	var reports atomic.Int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var sample wire.Metrics
		if r.URL.Path != "/report" || r.Method != "POST" || r.TLS.PeerCertificates[0].Subject.CommonName != "test-agent" || json.NewDecoder(r.Body).Decode(&sample) != nil || sample.OS != "windows" || len(sample.Volumes) == 0 {
			t.Error("invalid Windows report")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		reports.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	srv.TLS, err = ca.serverTLS()
	if err != nil {
		t.Fatal(err)
	}
	srv.StartTLS()
	defer srv.Close()
	if err = save(filepath.Join(dir, "agent.json"), wire.Config{CA: ca.Cert, Key: cert.Key, Cert: cert.Cert, Endpoint: srv.URL + "/report"}); err != nil {
		t.Fatal(err)
	}
	command := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", "../../.github/windows-service.ps1", dir)
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	if err = command.Run(); err != nil {
		t.Fatal(err)
	}
	if reports.Load() < 3 {
		t.Fatalf("only %d valid reports", reports.Load())
	}
}
