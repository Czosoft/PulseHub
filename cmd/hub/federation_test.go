package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"pulsehub/internal/wire"
	"testing"
	"time"
)

func TestFederation(t *testing.T) {
	open := func(dir string) *Hub {
		h, e := openHub(dir)
		if e != nil {
			t.Fatal(e)
		}
		return h
	}
	a, b := open(t.TempDir()), open(t.TempDir())
	serve := func(h *Hub) string {
		s := httptest.NewUnstartedServer(http.HandlerFunc(h.report))
		var e error
		s.TLS, e = h.db.CA.serverTLS()
		if e != nil {
			t.Fatal(e)
		}
		s.StartTLS()
		t.Cleanup(s.Close)
		return s.URL
	}
	aURL, bURL := serve(a), serve(b)
	api := func(h *Hub, method, path string, body any, status int) []byte {
		data, e := json.Marshal(body)
		if e != nil {
			t.Fatal(e)
		}
		req := httptest.NewRequest(method, "/api/"+path, bytes.NewReader(data))
		req.Header.Set("Authorization", "Bearer "+h.db.Token)
		w := httptest.NewRecorder()
		h.admin().ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: %d, want %d", method, path, w.Code, status)
		}
		return w.Body.Bytes()
	}
	issue := func(h *Hub, path, name, url string) wire.Config {
		fields := map[string]string{"Name": name, "Endpoint": url}
		if path == "nodes" {
			fields["Service"] = "db"
			fields["Region"] = "east"
		}
		var c wire.Config
		if err := json.Unmarshal(api(h, "POST", path, fields, 200), &c); err != nil {
			t.Fatal(err)
		}
		return c
	}
	issue(a, "nodes", "same", aURL)
	var local *Node
	for _, n := range a.db.Nodes {
		local = n
	}
	issue(a, "nodes", "private", aURL)
	device := issue(b, "nodes", "same", bURL)
	cfg := issue(b, "federation/incoming", "Hub1", bURL)
	id, err := credentialID(cfg)
	if err != nil {
		t.Fatal(err)
	}
	post := func(c wire.Config, endpoint string, want int) {
		client, e := c.Client()
		if e != nil {
			t.Fatal(e)
		}
		defer client.CloseIdleConnections()
		res, e := client.Post(endpoint, "application/json", bytes.NewBufferString(`{"OS":"linux","CPU":10,"Memory":40,"Disk":20}`))
		if e != nil {
			t.Fatal(e)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("wrong credential accepted: %d", res.StatusCode)
		}
	}
	post(device, cfg.Endpoint, 403)
	post(cfg, device.Endpoint, 403)
	req := map[string]any{"Name": "Hub3", "Credential": cfg, "Selected": []string{local.ID}}
	api(a, "POST", "federation/outgoing", req, 204)
	api(a, "POST", "federation/outgoing", req, 409)
	api(b, "POST", "federation/outgoing", req, 400)
	now := time.Now().Unix()
	a.links.Outgoing[id].Selected[local.ID] = now - 120
	sample := func(at int64) {
		if err := a.append(local, Point{At: at, Metrics: wire.Metrics{OS: "linux", CPU: 10, Memory: 70, Disk: 93, Volumes: []wire.Volume{{Path: "/data", Total: 100, Available: 7}}}}); err != nil {
			t.Fatal(err)
		}
	}
	sample(now - 90)
	a.push(id)
	sample(now - 60)
	sample(now - 30)
	sample(now)
	a.push(id)
	a.push(id)
	snapshot := b.links.received[id]
	if snapshot == nil || len(snapshot.Nodes) != 1 || len(snapshot.Nodes[local.ID].History) != 4 || snapshot.Nodes[local.ID].Last.At != now {
		t.Fatal("incorrect selection, duplicated or lost samples")
	}
	read := func(h *Hub) []View {
		out := api(h, "GET", "nodes", nil, 200)
		if bytes.Contains(out, []byte("PRIVATE KEY")) || bytes.Contains(out, []byte("private")) && h == b {
			t.Fatal("private data leaked")
		}
		var result struct{ Nodes []View }
		if json.Unmarshal(out, &result) != nil {
			t.Fatal("bad view")
		}
		return result.Nodes
	}
	views := read(b)
	if len(views) != 2 || views[1].Origin != "Hub1" || views[1].State != "warn" || views[1].ID == views[0].ID {
		t.Fatal("origin or local collision")
	}
	api(b, "DELETE", "nodes/"+views[1].ID, nil, 404)
	back := issue(a, "federation/incoming", "Hub3", aURL)
	revKey, _ := credentialID(back)
	reverse := map[string]any{"Name": "Hub1", "Credential": back, "Selected": []string{views[1].ID}}
	api(b, "POST", "federation/outgoing", reverse, 400)
	reverse["Selected"] = []string{views[0].ID}
	api(b, "POST", "federation/outgoing", reverse, 204)
	b.push(revKey)
	if len(read(a)) != 3 {
		t.Fatal("bidirectional sharing failed")
	}
	copyB := open(b.dir)
	copyB.links.received[id].At = now - 100
	if read(copyB)[1].State != "stale" {
		t.Fatal("hub loss treated as device failure")
	}
	copyA := open(a.dir)
	if copyA.links.Outgoing[id] == nil {
		t.Fatal("outgoing config lost")
	}
	api(a, "PUT", "federation/outgoing/"+id, map[string]any{"Name": "Hub3", "Selected": []string{}}, 204)
	a.push(id)
	if len(read(b)) != 1 {
		t.Fatal("unshared device retained")
	}
	api(b, "DELETE", "federation/in/"+id, nil, 204)
	a.push(id)
	if a.links.Outgoing[id].problem == "" {
		t.Fatal("revoked peer reported successfully")
	}
}
