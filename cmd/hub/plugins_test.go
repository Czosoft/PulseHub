package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPluginRegistry(t *testing.T) {
	data, dir := t.TempDir(), t.TempDir()
	h, err := openHub(data)
	if err != nil {
		t.Fatal(err)
	}
	key := "Bearer " + h.db.Token
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/healthz":
			w.Header().Set("X-Pulse-Plugin", "sample")
			w.WriteHeader(204)
		case "/":
			if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
				t.Error("credentials sent to static page")
			}
			if r.URL.Query().Get("shared") == "1" {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				io.WriteString(w, `<head><link rel="stylesheet" href="/style.css"></head>`+strings.Repeat("x", 5000))
				return
			}
			io.WriteString(w, "plugin page")
		case "/api/config":
			b, _ := io.ReadAll(r.Body)
			if r.Header.Get("Authorization") != key || r.Method != "PUT" || r.URL.RawQuery != "group=2" || string(b) != "payload" {
				t.Error("incorrect forwarded request")
			}
			w.Header().Set("Set-Cookie", "unexpected=value")
			w.WriteHeader(204)
		case "/api/redirect":
			http.Redirect(w, r, "/api/config", 302)
		default:
			t.Error("unexpected request", r.URL.Path)
		}
	}))
	defer target.Close()
	makeHandler := func() http.Handler {
		reg := newRegistry(dir, data, "127.0.0.1", &target.TLS.Certificates[0])
		reg.client.Transport.(*http.Transport).DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, target.Listener.Addr().String())
		}
		return h.adminWithPlugins(reg)
	}
	admin := makeHandler()
	request := func(method, path, body, auth string, code int) string {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", auth)
		r.Header.Set("Cookie", "private=value")
		w := httptest.NewRecorder()
		admin.ServeHTTP(w, r)
		if w.Code != code || w.Header().Get("Set-Cookie") != "" {
			t.Fatalf("%s %s: got %d %s", method, path, w.Code, w.Body.String())
		}
		return strings.TrimSpace(w.Body.String())
	}
	const list = "/api/plugins"
	request("GET", list, "", "", 401)
	if request("GET", list, "", key, 200) != "[]" {
		t.Fatal("expected empty registry")
	}
	for id, service := range map[string]string{"sample": "sample", "wrong": "other", "bad": "example.com", "loop": "hub"} {
		base := filepath.Join(dir, id)
		if err := os.Mkdir(base, 0755); err != nil {
			t.Fatal(err)
		}
		if err := save(filepath.Join(base, "plugin.json"), pluginManifest{id, id, "1.0", service, 8443, true, true}); err != nil {
			t.Fatal(err)
		}
	}
	check := func(enabled bool) {
		var rows []pluginInfo
		if err := json.Unmarshal([]byte(request("GET", list, "", key, 200)), &rows); err != nil || len(rows) != 2 || rows[0].ID != "sample" || rows[0].Enabled != enabled || rows[0].Online != enabled || rows[1].Online {
			t.Fatal(rows, err)
		}
	}
	check(true)
	const page = "/plugins/sample/"
	if request("GET", page, "", key, 200) != "plugin page" {
		t.Fatal("missing page")
	}
	shared := request("GET", page+"?shared=1", "", key, 200)
	if shared != `<head><script src="/theme.js"></script><link rel="stylesheet" href="/style.css"></head>`+strings.Repeat("x", 5000) {
		t.Fatal("shared plugin page did not inherit the theme or lost content")
	}
	request("GET", page+"api/config", "", "", 401)
	request("PUT", page+"api/config?group=2", "payload", key, 204)
	request("GET", page+"api/redirect", "", key, 502)
	request("GET", page+"plugin.json", "", key, 404)
	request("GET", page+"api/%2e%2e/secret", "", key, 400)
	request("PUT", list+"/sample", `{"Enabled":false}`, "", 401)
	request("PUT", list+"/sample", `{"Enabled":false}`, key, 204)
	admin = makeHandler()
	check(false)
	request("GET", page, "", key, 404)
	request("GET", page+"api/config", "", key, 404)
	request("PUT", list+"/sample", `{"Enabled":true}`, key, 204)
	check(true)
	target.Close()
	request("GET", page, "", key, 502)
	request("GET", "/api/nodes", "", key, 200)
	if err := os.Remove(filepath.Join(dir, "sample", "plugin.json")); err != nil {
		t.Fatal(err)
	}
	request("GET", page, "", key, 404)
}
