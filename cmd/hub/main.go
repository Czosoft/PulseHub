package main

import (
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"pulsehub/internal/wire"
	"strconv"
	"strings"
	"time"
)

//go:embed web
var web embed.FS

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	limit := int64(4096)
	if _, ok := dst.(*wire.Metrics); ok {
		// Allow for JSON escaping of the bounded mount paths.
		limit = 256 << 10
	}
	return decodeLimit(w, r, dst, limit)
}
func decodeLimit(w http.ResponseWriter, r *http.Request, dst any, limit int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(dst) != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid request", 400)
		return false
	}
	return true
}
func validMetrics(m *wire.Metrics) bool {
	return len(m.Volumes) <= wire.MaxVolumes && m.SummarizeVolumes() == nil &&
		(m.OS == "windows" || m.OS == "linux") && m.Uptime >= 0 && m.CPU >= 0 && m.CPU <= 100 &&
		m.Memory >= 0 && m.Memory <= 100 && m.Disk >= 0 && m.Disk <= 100
}
func (h *Hub) report(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" && r.URL.Path == syncPath {
		h.receive(w, r)
		return
	}
	if r.Method != "POST" || r.URL.Path != "/report" {
		http.NotFound(w, r)
		return
	}
	if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 {
		w.WriteHeader(403)
		return
	}
	id := r.TLS.VerifiedChains[0][0].Subject.CommonName
	var m wire.Metrics
	m.CPU = -1
	m.Memory = -1
	m.Disk = -1
	if !decode(w, r, &m) {
		return
	}
	if !validMetrics(&m) {
		w.WriteHeader(400)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	n := h.db.Nodes[id]
	if n == nil {
		w.WriteHeader(403)
		return
	}
	now := time.Now().Unix()
	if n.Last != nil && now-n.Last.At < 20 {
		w.WriteHeader(429)
		return
	}
	if e := h.append(n, Point{now, m}); e != nil {
		log.Print(e)
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(204)
}
func (h *Hub) admin() http.Handler {
	return h.adminWithPlugins(newRegistry("", h.dir, "", nil))
}
func (h *Hub) adminWithPlugins(plugins *registry) http.Handler {
	mux := http.NewServeMux()
	h.linkRoutes(mux)
	mux.HandleFunc("GET /api/plugins", plugins.list)
	mux.HandleFunc("PUT /api/plugins/{id}", plugins.toggle)
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
		mux.HandleFunc(method+" /plugins/{id}/{path...}", func(w http.ResponseWriter, r *http.Request) { plugins.serve(h.db.Token, w, r) })
	}
	files, _ := fs.Sub(web, "web")
	mux.Handle("GET /", http.FileServerFS(files))
	mux.HandleFunc("GET /api/nodes", func(w http.ResponseWriter, r *http.Request) {
		span, _ := strconv.ParseInt(r.URL.Query().Get("span"), 10, 64)
		if span != 21600 && span != 86400 {
			span = 3600
		}
		h.mu.Lock()
		data := h.snapshot(span)
		h.mu.Unlock()
		json.NewEncoder(w).Encode(data)
	})
	mux.HandleFunc("POST /api/nodes", h.create)
	mux.HandleFunc("PATCH /api/nodes/{id}", h.editNode)
	mux.HandleFunc("DELETE /api/nodes/{id}", func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		defer h.mu.Unlock()
		n := h.db.Nodes[r.PathValue("id")]
		if n == nil {
			w.WriteHeader(404)
			return
		}
		if e := h.revoke(n); e != nil {
			log.Print(e)
			w.WriteHeader(500)
			return
		}
		w.WriteHeader(204)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+h.db.Token)) != 1 {
				w.WriteHeader(401)
				return
			}
			w.Header().Set("Content-Type", "application/json")
		}
		mux.ServeHTTP(w, r)
	})
}

// Caller holds h.mu so name checks and changes are atomic.
func (h *Hub) nameTaken(name, exceptID string) bool {
	for id, n := range h.db.Nodes {
		if id != exceptID && strings.EqualFold(n.Name, name) {
			return true
		}
	}
	return false
}

func (h *Hub) editNode(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name, Service, Region *string }
	if !decode(w, r, &req) {
		return
	}
	if req.Name == nil && req.Service == nil && req.Region == nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	for _, value := range []*string{req.Name, req.Service, req.Region} {
		if value != nil && !valid(*value) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	n := h.db.Nodes[r.PathValue("id")]
	if n == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if req.Name != nil && h.nameTaken(*req.Name, n.ID) {
		w.WriteHeader(http.StatusConflict)
		return
	}
	oldName, oldService, oldRegion := n.Name, n.Service, n.Region
	if req.Name != nil {
		n.Name = *req.Name
	}
	if req.Service != nil {
		n.Service = *req.Service
	}
	if req.Region != nil {
		n.Region = *req.Region
	}
	if err := h.persist(); err != nil {
		n.Name, n.Service, n.Region = oldName, oldService, oldRegion
		log.Print(err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Hub) create(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name, Region, Service, Endpoint string }
	if !decode(w, r, &req) {
		return
	}
	u, e := url.Parse(req.Endpoint)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || !valid(req.Name) || !valid(req.Service) || !valid(req.Region) {
		w.WriteHeader(400)
		return
	}
	u.Path = "/report"
	id := random(16)
	leaf, e := h.db.CA.issue(id, x509.ExtKeyUsageClientAuth)
	if e != nil {
		w.WriteHeader(500)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.nameTaken(req.Name, "") {
		w.WriteHeader(409)
		return
	}
	h.db.Nodes[id] = &Node{ID: id, Name: req.Name, Region: req.Region, Service: req.Service, Created: time.Now().Unix()}
	if e = h.persist(); e != nil {
		delete(h.db.Nodes, id)
		log.Print(e)
		w.WriteHeader(500)
		return
	}
	json.NewEncoder(w).Encode(wire.Config{Endpoint: u.String(), CA: h.db.CA.Cert, Cert: leaf.Cert, Key: leaf.Key})
}
func server(addr string, handler http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: handler, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
}
func main() {
	dir := flag.String("data", "data", "private state directory")
	initialize := flag.Bool("init-data", false, "prepare empty Docker data directory and exit")
	admin := flag.String("admin", "127.0.0.1:8080", "dashboard listen address")
	ingest := flag.String("ingest", "127.0.0.1:9443", "mTLS listen address")
	flag.Parse()
	if *initialize {
		if err := prepareDataDir("/data"); err != nil {
			log.Fatal(err)
		}
		return
	}
	if flag.Arg(0) == "fingerprint" {
		if err := dashboardFingerprint(*dir); err != nil {
			log.Fatal(err)
		}
		return
	}
	h, e := openHub(*dir)
	if e != nil {
		log.Fatal(e)
	}
	if flag.Arg(0) == "token" {
		fmt.Println(h.db.Token)
		return
	}
	tlsConf, e := h.db.CA.serverTLS()
	if e != nil {
		log.Fatal(e)
	}
	s := server(*ingest, http.HandlerFunc(h.report))
	s.TLSConfig = tlsConf
	panel := server(*admin, nil)
	host := os.Getenv("PULSE_ADMIN_IP")
	var pluginCert *tls.Certificate
	if host != "" {
		cert, err := dashboardCert(*dir, host)
		if err != nil {
			log.Fatal(err)
		}
		panel.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert}}
		pluginCert = &cert
	}
	panel.Handler = h.adminWithPlugins(newRegistry(os.Getenv("PULSE_PLUGIN_DIR"), h.dir, host, pluginCert))
	log.Printf("dashboard %s  |  reports https://%s", *admin, *ingest)
	go func() { log.Fatal(s.ListenAndServeTLS("", "")) }()
	go h.runSync()
	if panel.TLSConfig != nil {
		log.Fatal(panel.ListenAndServeTLS("", ""))
	}
	log.Fatal(panel.ListenAndServe())
}
