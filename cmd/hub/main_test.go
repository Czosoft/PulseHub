package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"pulsehub/internal/wire"
	"testing"
)

func TestPrivateHub(t *testing.T) {
	dir := t.TempDir()
	h, e := openHub(dir)
	if e != nil {
		t.Fatal(e)
	}
	admin := h.admin()
	request := func(method, path, body, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		admin.ServeHTTP(w, req)
		return w
	}
	if request("GET", "/api/nodes", "", "wrong").Code != 401 {
		t.Fatal("private nodes visible")
	}
	s := httptest.NewUnstartedServer(http.HandlerFunc(h.report))
	s.TLS, e = h.db.CA.serverTLS()
	if e != nil {
		t.Fatal(e)
	}
	s.StartTLS()
	defer s.Close()
	if r, e := s.Client().Post(s.URL+"/report", "application/json", nil); e == nil {
		r.Body.Close()
		t.Fatal("anonymous client accepted")
	}
	w := request("POST", "/api/nodes", `{"Name":"node","Region":"east","Service":"db","Endpoint":"`+s.URL+`"}`, h.db.Token)
	var cfg wire.Config
	if e = json.Unmarshal(w.Body.Bytes(), &cfg); e != nil {
		t.Fatal(e)
	}
	client, e := cfg.Client()
	if e != nil {
		t.Fatal(e)
	}
	post := func(expected int) {
		res, e := client.Post(cfg.Endpoint, "application/json", bytes.NewBufferString(`{"OS":"linux","CPU":12,"Memory":90,"Disk":20}`))
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		if res.StatusCode != expected {
			t.Fatalf("got %d expected %d", res.StatusCode, expected)
		}
	}
	post(204)
	for id := range h.db.Nodes {
		path := "/api/nodes/" + id
		if request("PATCH", path, `{"Name":"改名"}`, "wrong").Code != 401 ||
			request("PATCH", path, `{"Name":"  "}`, h.db.Token).Code != 400 ||
			request("PATCH", path, `{"Name":"改名","ID":"other"}`, h.db.Token).Code != 400 ||
			request("PATCH", path, `{"Name":"华东主机"}`, h.db.Token).Code != 204 ||
			request("PATCH", path, `{"Service":"研发","Region":"上海"}`, h.db.Token).Code != 204 ||
			request("PATCH", path, `{"Service":"覆盖","Region":" "}`, h.db.Token).Code != 400 ||
			request("PATCH", path, `{"Name":"覆盖","Service":""}`, h.db.Token).Code != 400 {
			t.Fatal("unexpected node edit response")
		}
	}
	post(429)
	loaded, e := openHub(dir)
	if e != nil {
		t.Fatal(e)
	}
	if len(loaded.db.Nodes) != 1 {
		t.Fatal("registration lost")
	}
	for id, n := range loaded.db.Nodes {
		if n.Name != "华东主机" || n.Service != "研发" || n.Region != "上海" || len(n.History) != 1 {
			t.Fatal("node metadata or history lost after edit")
		}
		if n.Last == nil || state(n.Last, n.Last.At) != "warn" || state(n.Last, n.Last.At+90) != "down" {
			t.Fatal("unexpected status")
		}
		if request("DELETE", "/api/nodes/"+id, "", h.db.Token).Code != 204 {
			t.Fatal("revoke failed")
		}
	}
	post(403)
	loaded, e = openHub(dir)
	if e != nil || len(loaded.db.Nodes) != 0 {
		t.Fatal("revocation lost")
	}
}
func TestMissingData(t *testing.T) {
	const now = 200000
	n := Node{}
	if view(&n, now, 3600).State != "pending" {
		t.Fatal("never reported")
	}
	n.History = []Point{{At: now - 7201}, {At: now - 30, Metrics: wire.Metrics{CPU: 33}}}
	n.Last = &n.History[1]
	v := view(&n, now, 3600)
	if v.Hours[22] != "down" || v.Hours[23] != "ok" || v.Trend[0] != nil || v.Trend[59][0] != 33 {
		t.Fatal("bad gap handling")
	}
}
