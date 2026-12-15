package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"pulsehub/internal/wire"
	"regexp"
	"strings"
	"time"
)

const syncPath = "/federation/report"
const maxShared = 64

var peerID = regexp.MustCompile("^hub-[a-f0-9]{32}$")
var deviceID = regexp.MustCompile("^[a-f0-9]{32}$")

// Incoming and outgoing credentials are independent, even for the same partner.
// Only local registrations live in db.Nodes. Imported nodes never enter it.
type federation struct {
	Incoming map[string]string
	Outgoing map[string]*target
	received map[string]*received
}
type target struct {
	Name       string
	Credential wire.Config
	Selected   map[string]int64 // first permitted timestamp per local device
	last       int64
	problem    string
	ack        map[string]int64
}
type received struct {
	At    int64
	Nodes map[string]*Node
}
type linkView struct {
	ID, Name, Direction, Problem, Endpoint string
	Last                                   int64
	Count                                  int
	Selected                               []string
}

func (h *Hub) linksFile() string         { return filepath.Join(h.dir, "federation.json") }
func (h *Hub) peerFile(id string) string { return filepath.Join(h.dir, "peer-"+id+".json") }
func (h *Hub) loadLinks() error {
	f := &h.links
	f.Incoming = make(map[string]string)
	f.Outgoing = make(map[string]*target)
	f.received = make(map[string]*received)
	b, err := os.ReadFile(h.linksFile())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, f); err != nil {
		return err
	}
	if f.Incoming == nil || f.Outgoing == nil {
		return errors.New("invalid federation config")
	}
	for id := range f.Incoming {
		if !peerID.MatchString(id) {
			return errors.New("invalid source ID")
		}
		b, err = os.ReadFile(h.peerFile(id))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		var snapshot received
		if err = json.Unmarshal(b, &snapshot); err != nil {
			return err
		}
		f.received[id] = &snapshot
	}
	for id, d := range f.Outgoing {
		if d == nil || !peerID.MatchString(id) || len(d.Selected) > maxShared {
			return errors.New("invalid destination")
		}
		key, err := credentialID(d.Credential)
		// Expiry must stop this connection, not local monitoring on restart.
		var invalid x509.CertificateInvalidError
		if errors.As(err, &invalid) && invalid.Reason == x509.Expired {
			err = nil
		}
		if err != nil || id != key {
			return errors.New("invalid federation credential")
		}
	}
	return nil
}

// Never expose the signing material through the status response.
func (h *Hub) linkViews(now, span int64, nodes *[]View) []linkView {
	var result []linkView
	for id, name := range h.links.Incoming {
		l := linkView{ID: id, Name: name, Direction: "in"}
		if s := h.links.received[id]; s != nil {
			l.Last = s.At
			l.Count = len(s.Nodes)
			for _, n := range s.Nodes {
				v := view(n, now, span)
				v.Origin = name
				v.OriginID = id
				v.ID = id + "." + n.ID
				if now-s.At >= 90 {
					v.State = "stale"
					for i, status := range v.Hours {
						if status == "down" && now-int64(23-i)*3600 > s.At {
							v.Hours[i] = ""
						}
					}
				}
				*nodes = append(*nodes, v)
			}
		}
		result = append(result, l)
	}
	for id, d := range h.links.Outgoing {
		l := linkView{ID: id, Name: d.Name, Direction: "out", Last: d.last, Problem: d.problem, Endpoint: d.Credential.Endpoint}
		for node := range d.Selected {
			if h.db.Nodes[node] != nil {
				l.Selected = append(l.Selected, node)
			}
		}
		l.Count = len(l.Selected)
		result = append(result, l)
	}
	return result
}

func (h *Hub) linkRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/federation/incoming", h.issueLink)
	mux.HandleFunc("POST /api/federation/outgoing", h.share)
	mux.HandleFunc("PUT /api/federation/outgoing/{id}", h.share)
	mux.HandleFunc("DELETE /api/federation/{direction}/{id}", h.removeLink)
}

func validAddress(raw, path string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && u.RawPath == "" && u.Path == path && !u.ForceQuery
}

func (h *Hub) issueLink(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name, Endpoint string }
	if !decode(w, r, &req) {
		return
	}
	endpoint := strings.TrimSuffix(req.Endpoint, "/")
	if !valid(req.Name) || !validAddress(endpoint, "") {
		w.WriteHeader(400)
		return
	}
	id := "hub-" + random(16)
	leaf, err := h.db.CA.issue(id, x509.ExtKeyUsageClientAuth)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, name := range h.links.Incoming {
		if strings.EqualFold(name, req.Name) {
			w.WriteHeader(409)
			return
		}
	}
	h.links.Incoming[id] = req.Name
	if save(h.linksFile(), h.links) != nil {
		delete(h.links.Incoming, id)
		w.WriteHeader(500)
		return
	}
	json.NewEncoder(w).Encode(wire.Config{Endpoint: endpoint + syncPath, CA: h.db.CA.Cert, Cert: leaf.Cert, Key: leaf.Key})
}

func credentialID(c wire.Config) (string, error) {
	bad := errors.New("invalid federation credentials")
	if !validAddress(c.Endpoint, syncPath) {
		return "", bad
	}
	pair, err := tls.X509KeyPair([]byte(c.Cert), []byte(c.Key))
	if err != nil {
		return "", bad
	}
	cert, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil || !peerID.MatchString(cert.Subject.CommonName) {
		return "", bad
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(c.CA)) {
		return "", bad
	}
	_, err = cert.Verify(x509.VerifyOptions{Roots: roots, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}})
	return cert.Subject.CommonName, err
}

func (h *Hub) share(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name       string
		Credential wire.Config
		Selected   []string
	}
	if !decodeLimit(w, r, &req, 32<<10) {
		return
	}
	if len(req.Selected) > maxShared || !valid(req.Name) {
		w.WriteHeader(400)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	id := r.PathValue("id")
	old := h.links.Outgoing[id]
	if r.Method == "POST" {
		var err error
		id, err = credentialID(req.Credential)
		if err != nil || strings.TrimSpace(req.Credential.CA) == strings.TrimSpace(h.db.CA.Cert) || len(req.Selected) == 0 {
			w.WriteHeader(400)
			return
		}
		if h.links.Outgoing[id] != nil {
			w.WriteHeader(409)
			return
		}
	} else {
		if old == nil {
			w.WriteHeader(404)
			return
		}
		req.Credential = old.Credential
	}
	for key, d := range h.links.Outgoing {
		if key != id && (strings.EqualFold(d.Name, req.Name) || d.Credential.CA == req.Credential.CA) {
			w.WriteHeader(409)
			return
		}
	}
	next := &target{Name: req.Name, Credential: req.Credential, Selected: make(map[string]int64)}
	for _, key := range req.Selected {
		if h.db.Nodes[key] == nil || next.Selected[key] != 0 {
			w.WriteHeader(400)
			return
		}
		since := time.Now().Unix()
		if old != nil && old.Selected[key] > 0 {
			since = old.Selected[key]
		}
		next.Selected[key] = since
	}
	h.links.Outgoing[id] = next
	if save(h.linksFile(), h.links) != nil {
		if old != nil {
			h.links.Outgoing[id] = old
		} else {
			delete(h.links.Outgoing, id)
		}
		w.WriteHeader(500)
		return
	}
	h.notifySync()
	w.WriteHeader(204)
}

func (h *Hub) removeLink(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	h.mu.Lock()
	defer h.mu.Unlock()
	switch r.PathValue("direction") {
	case "in":
		name, ok := h.links.Incoming[id]
		if !ok {
			w.WriteHeader(404)
			return
		}
		delete(h.links.Incoming, id)
		if save(h.linksFile(), h.links) != nil {
			h.links.Incoming[id] = name
			w.WriteHeader(500)
			return
		}
		delete(h.links.received, id)
		if err := os.Remove(h.peerFile(id)); err != nil && !errors.Is(err, os.ErrNotExist) {
			w.WriteHeader(500)
			return
		}
	case "out":
		d := h.links.Outgoing[id]
		if d == nil {
			w.WriteHeader(404)
			return
		}
		delete(h.links.Outgoing, id)
		if save(h.linksFile(), h.links) != nil {
			h.links.Outgoing[id] = d
			w.WriteHeader(500)
			return
		}
	default:
		w.WriteHeader(404)
		return
	}
	w.WriteHeader(204)
}
