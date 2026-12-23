package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type pluginManifest struct {
	ID, Name, Version, Service string
	Port                       int
	Enabled, Overview          bool
}
type pluginInfo struct {
	ID, Name, Version         string
	Enabled, Online, Overview bool
}
type registry struct {
	dir, preferences string
	client           *http.Client
	mu               sync.Mutex
}

var pluginID = regexp.MustCompile("^[a-z][a-z0-9-]{0,47}$")
var pluginAsset = regexp.MustCompile("^[a-zA-Z0-9_-]+[.](js|css|svg|png|ico|woff2)$")

func newRegistry(dir, data, host string, cert *tls.Certificate) *registry {
	p := &registry{dir: dir, preferences: filepath.Join(data, "disabled-plugins.json")}
	if dir == "" || host == "" || cert == nil {
		return p
	}
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		return p
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	tr := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, ServerName: host, MinVersion: tls.VersionTLS12}, TLSHandshakeTimeout: 3 * time.Second, IdleConnTimeout: 30 * time.Second, MaxResponseHeaderBytes: 16384}
	p.client = &http.Client{Transport: tr, Timeout: 11 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return p
}

// Only local, operator-installed manifests may supply a Docker service name.
// Never accept a destination URL from a browser, a query parameter or a header.
func (p *registry) read(id string) (pluginManifest, bool) {
	var v pluginManifest
	if p.dir == "" || !pluginID.MatchString(id) {
		return v, false
	}
	dir := filepath.Join(p.dir, id)
	info, e := os.Lstat(dir)
	if e != nil || !info.IsDir() {
		return v, false
	}
	path := filepath.Join(dir, "plugin.json")
	info, e = os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || info.Size() > 4096 {
		return v, false
	}
	b, e := os.ReadFile(path)
	if e != nil || json.Unmarshal(b, &v) != nil || v.ID != id || !valid(v.Name) || !valid(v.Version) || !pluginID.MatchString(v.Service) || v.Service == "hub" || v.Service == "localhost" || v.Port < 1 || v.Port > 65535 {
		return v, false
	}
	return v, true
}
func (p *registry) disabled() (map[string]bool, error) {
	flags := map[string]bool{}
	b, err := os.ReadFile(p.preferences)
	if errors.Is(err, os.ErrNotExist) {
		return flags, nil
	}
	if err != nil || json.Unmarshal(b, &flags) != nil || flags == nil {
		return nil, errors.New("invalid plugin preferences")
	}
	return flags, nil
}
func (v pluginManifest) endpoint() string {
	return "https://" + v.Service + ":" + strconv.Itoa(v.Port) + "/"
}

func (p *registry) list(w http.ResponseWriter, r *http.Request) {
	rows := []pluginInfo{}
	flags, err := p.disabled()
	if err != nil {
		http.Error(w, "插件设置读取失败", 500)
		return
	}
	var entries []os.DirEntry
	if p.dir != "" {
		entries, err = os.ReadDir(p.dir)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			http.Error(w, "插件目录不可用", 500)
			return
		}
	}
	var targets []pluginManifest
	for _, entry := range entries {
		v, ok := p.read(entry.Name())
		if !ok {
			continue
		}
		rows = append(rows, pluginInfo{v.ID, v.Name, v.Version, v.Enabled && !flags[v.ID], false, v.Overview})
		targets = append(targets, v)
	}
	// Probe independently of /api/nodes. One failed container cannot stall the dashboard.
	ctx, cancel := context.WithTimeout(r.Context(), 1800*time.Millisecond)
	defer cancel()
	var wg sync.WaitGroup
	for i, v := range targets {
		if p.client == nil || !rows[i].Enabled {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			req, _ := http.NewRequestWithContext(ctx, "GET", v.endpoint()+"healthz", nil)
			res, e := p.client.Do(req)
			if e == nil {
				res.Body.Close()
				rows[i].Online = res.StatusCode == 204 && res.Header.Get("X-Pulse-Plugin") == v.ID
			}
		}()
	}
	wg.Wait()
	json.NewEncoder(w).Encode(rows)
}

func (p *registry) toggle(w http.ResponseWriter, r *http.Request) {
	v, ok := p.read(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	var req struct{ Enabled *bool }
	if !decode(w, r, &req) {
		return
	}
	if req.Enabled == nil || *req.Enabled && !v.Enabled {
		http.Error(w, "请检查插件清单中的 enabled 设置", 400)
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	flags, err := p.disabled()
	if err == nil {
		if *req.Enabled {
			delete(flags, v.ID)
		} else {
			flags[v.ID] = true
		}
		err = save(p.preferences, flags)
	}
	if err != nil {
		http.Error(w, "插件设置保存失败", 500)
		return
	}
	w.WriteHeader(204)
}

func (p *registry) serve(key string, w http.ResponseWriter, r *http.Request) {
	v, ok := p.read(r.PathValue("id"))
	disabled, err := p.disabled()
	if !ok || !v.Enabled || err != nil || disabled[v.ID] {
		http.NotFound(w, r)
		return
	}
	path := r.PathValue("path")
	// Public files contain no configuration. All data and writes require Hub login.
	api := strings.HasPrefix(path, "api/")
	if !api && ((path != "" && !pluginAsset.MatchString(path)) || r.Method != "GET" && r.Method != "HEAD") {
		http.NotFound(w, r)
		return
	}
	if api && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+key)) != 1 {
		w.WriteHeader(401)
		return
	}
	if strings.ContainsAny(path, "\\?#%") || strings.Contains(path, "..") || strings.Contains(path, "//") || r.URL.RawPath != "" {
		http.Error(w, "invalid plugin path", 400)
		return
	}
	if p.client == nil {
		pluginUnavailable(w, path)
		return
	}
	var body io.Reader
	if r.Body != http.NoBody && r.Body != nil {
		body = http.MaxBytesReader(w, r.Body, 1<<20)
	}
	req, e := http.NewRequestWithContext(r.Context(), r.Method, v.endpoint()+path, body)
	if e != nil {
		http.Error(w, "invalid plugin request", 400)
		return
	}
	req.URL.RawQuery = r.URL.RawQuery
	if api {
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", r.Header.Get("Content-Type"))
	}
	res, e := p.client.Do(req)
	if e != nil {
		pluginUnavailable(w, path)
		return
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 && res.StatusCode < 400 {
		pluginUnavailable(w, path)
		return
	}
	w.Header().Set("Content-Type", res.Header.Get("Content-Type"))
	w.WriteHeader(res.StatusCode)
	// Only pages using the shared Hub stylesheet inherit the browser's theme.
	// Inspect a bounded prefix so assets and API responses still stream unchanged.
	if path == "" && r.Method == "GET" && res.StatusCode == http.StatusOK && strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		const stylesheet = `<link rel="stylesheet" href="/style.css">`
		const theme = `<script src="/theme.js"></script>`
		head, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		if !bytes.Contains(head, []byte(theme)) {
			head = bytes.Replace(head, []byte(stylesheet), []byte(theme+stylesheet), 1)
		}
		w.Write(head)
	}
	io.Copy(w, res.Body)
}
func pluginUnavailable(w http.ResponseWriter, path string) {
	if path != "" {
		http.Error(w, "插件暂不可用", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(502)
	io.WriteString(w, `<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>插件暂不可用</title><script src="/theme.js"></script><link rel="stylesheet" href="/style.css"><main class="wrap"><h1>插件暂不可用</h1><p>请检查插件容器，稍后再试。</p><a class="sub" href="/">返回 PulseHub</a></main></html>`)
}
