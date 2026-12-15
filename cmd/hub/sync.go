package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"pulsehub/internal/wire"
	"time"
)

// The roster is authoritative, even when empty. Only measurements since the
// last successful push are included in Samples. Last retains the source time.
type batch struct{ Nodes []sharedNode }
type sharedNode struct {
	ID, Name, Region, Service string
	Last                      *Point
	Samples                   [][4]float64
}

func (h *Hub) notifySync() {
	select {
	case h.wake <- struct{}{}:
	default:
	}
}

func (h *Hub) runSync() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		h.mu.Lock()
		ids := make([]string, 0, len(h.links.Outgoing))
		for id := range h.links.Outgoing {
			ids = append(ids, id)
		}
		h.mu.Unlock()
		done := make(chan struct{}, len(ids))
		for _, id := range ids {
			go func(key string) { h.push(key); done <- struct{}{} }(id)
		}
		for range ids {
			<-done
		}
		select {
		case <-h.wake:
		case <-ticker.C:
		}
	}
}

func (h *Hub) push(id string) {
	h.mu.Lock()
	d := h.links.Outgoing[id]
	if d == nil {
		h.mu.Unlock()
		return
	}
	b := batch{Nodes: []sharedNode{}}
	ack := make(map[string]int64)
	for key, since := range d.Selected {
		n := h.db.Nodes[key]
		if n == nil {
			continue
		}
		item := sharedNode{ID: key, Name: n.Name, Region: n.Region, Service: n.Service, Last: n.Last}
		if n.Last != nil {
			ack[key] = n.Last.At
			for _, p := range n.History {
				if p.At >= since && p.At > d.ack[key] && p.At < n.Last.At {
					item.Samples = append(item.Samples, [4]float64{float64(p.At), p.CPU, p.Memory, p.Disk})
				}
			}
		}
		b.Nodes = append(b.Nodes, item)
	}
	h.mu.Unlock()
	problem := sendBatch(d.Credential, b)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.links.Outgoing[id] != d {
		return
	}
	d.problem = problem
	if problem == "" {
		d.ack = ack
		d.last = time.Now().Unix()
	}
}
func sendBatch(cfg wire.Config, b batch) string {
	client, err := cfg.Client()
	if err != nil {
		return "登记凭据无效"
	}
	defer client.CloseIdleConnections()
	data, err := json.Marshal(b)
	if err != nil {
		return "采样数据无效"
	}
	res, err := client.Post(cfg.Endpoint, "application/json", bytes.NewReader(data))
	if err != nil {
		return "连接失败，请检查地址、网络和证书"
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 204:
		return ""
	case 403:
		return "接收方未授权或已撤销登记"
	case 400:
		return "接收方拒绝数据，请检查两端时间和版本"
	default:
		return "同步失败，HTTP " + res.Status
	}
}

func (h *Hub) receive(w http.ResponseWriter, r *http.Request) {
	if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 {
		w.WriteHeader(403)
		return
	}
	id := r.TLS.VerifiedChains[0][0].Subject.CommonName
	h.mu.Lock()
	_, allowed := h.links.Incoming[id]
	h.mu.Unlock()
	if !allowed || !peerID.MatchString(id) {
		w.WriteHeader(403)
		return
	}
	var b batch
	if !decodeLimit(w, r, &b, 32<<20) {
		return
	}
	if b.Nodes == nil || len(b.Nodes) > maxShared {
		w.WriteHeader(400)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.links.Incoming[id]; !ok {
		w.WriteHeader(403)
		return
	}
	now := time.Now().Unix()
	next := &received{At: now, Nodes: make(map[string]*Node)}
	prev := h.links.received[id]
	for _, item := range b.Nodes {
		var old *Node
		if prev != nil {
			old = prev.Nodes[item.ID]
		}
		n := item.merge(old, now)
		if n == nil || next.Nodes[item.ID] != nil {
			w.WriteHeader(400)
			return
		}
		next.Nodes[item.ID] = n
	}
	if save(h.peerFile(id), next) != nil {
		w.WriteHeader(500)
		return
	}
	h.links.received[id] = next
	w.WriteHeader(204)
}

func (s sharedNode) merge(old *Node, now int64) *Node {
	if !deviceID.MatchString(s.ID) || !valid(s.Name) || !valid(s.Region) || !valid(s.Service) || len(s.Samples) > 4321 {
		return nil
	}
	n := &Node{ID: s.ID, Name: s.Name, Region: s.Region, Service: s.Service, Created: now, Last: s.Last}
	if old != nil && old.Last != nil && (s.Last == nil || s.Last.At < old.Last.At) {
		return nil
	}
	if s.Last == nil {
		if len(s.Samples) != 0 {
			return nil
		}
		return n
	}
	if s.Last.At <= 0 || s.Last.At > now+60 || !validMetrics(&s.Last.Metrics) {
		return nil
	}
	var cursor int64
	if old != nil {
		n.Created = old.Created
		for _, p := range old.History {
			if p.At >= now-86400 && p.At < s.Last.At {
				p.Volumes = nil
				n.History = append(n.History, p)
				cursor = p.At
			}
		}
	}
	for _, pt := range s.Samples {
		at := int64(pt[0])
		if at <= 0 || float64(at) != pt[0] || at >= s.Last.At {
			return nil
		}
		if at <= cursor || at < now-86400 {
			continue
		}
		m := wire.Metrics{OS: s.Last.OS, CPU: pt[1], Memory: pt[2], Disk: pt[3]}
		if !validMetrics(&m) {
			return nil
		}
		n.History = append(n.History, Point{At: at, Metrics: m})
		cursor = at
	}
	last := *s.Last
	last.Volumes = nil
	n.History = append(n.History, last)
	if len(n.History) > 4321 {
		n.History = n.History[len(n.History)-4321:]
	}
	return n
}
