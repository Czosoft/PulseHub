package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"pulsehub/internal/wire"
	"strings"
	"sync"
	"time"
)

type Point struct {
	At int64
	wire.Metrics
}
type Node struct {
	ID, Name, Region, Service string
	Created                   int64
	Last                      *Point
	History                   []Point
}
type Record struct {
	Token string
	CA    pair
	Nodes map[string]*Node
}
type Hub struct {
	mu    sync.Mutex
	dir   string
	db    Record
	links federation
	wake  chan struct{}
}

func (h *Hub) persist() error {
	// Persist registration separately from the bounded sample history.
	meta := h.db
	meta.Nodes = make(map[string]*Node)
	for id, n := range h.db.Nodes {
		cp := *n
		cp.History = nil
		cp.Last = nil
		meta.Nodes[id] = &cp
	}
	return save(filepath.Join(h.dir, "hub.json"), meta)
}
func openHub(dir string) (*Hub, error) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	h := &Hub{dir: dir, wake: make(chan struct{}, 1)}
	if err := h.loadLinks(); err != nil {
		return nil, err
	}
	raw, e := os.ReadFile(filepath.Join(dir, "hub.json"))
	if errors.Is(e, os.ErrNotExist) {
		ca, e := pair{}.issue("PulseHub CA", 0)
		if e != nil {
			return nil, e
		}
		h.db = Record{random(32), ca, map[string]*Node{}}
		return h, h.persist()
	}
	if e != nil {
		return nil, e
	}
	if e = json.Unmarshal(raw, &h.db); e != nil {
		return nil, e
	}
	if len(h.db.Token) != 64 || h.db.CA.Key == "" || h.db.Nodes == nil {
		return nil, fmt.Errorf("invalid hub data")
	}
	for _, n := range h.db.Nodes {
		raw, e = os.ReadFile(h.file(n))
		if errors.Is(e, os.ErrNotExist) {
			continue
		}
		if e != nil {
			return nil, e
		}
		if e = json.Unmarshal(raw, &n.History); e != nil {
			return nil, e
		}
		if len(n.History) > 0 {
			v := n.History[len(n.History)-1]
			n.Last = &v
		}
	}
	return h, nil
}
func (h *Hub) file(n *Node) string { return filepath.Join(h.dir, n.ID+".json") }
func (h *Hub) append(n *Node, p Point) error {
	history := n.History
	for len(history) > 0 && (history[0].At < p.At-86400 || len(history) >= 4321) {
		history = history[1:]
	}
	// Only the latest snapshot needs per-volume details. Preserve the old
	// in-memory snapshot if writing the replacement fails.
	if len(history) > 0 && history[len(history)-1].Volumes != nil {
		history = append(make([]Point, 0, len(history)+1), history...)
		history[len(history)-1].Volumes = nil
	}
	history = append(history, p)
	if e := save(h.file(n), history); e != nil {
		return e
	}
	n.History = history
	n.Last = &p
	return nil
}
func (h *Hub) revoke(n *Node) error {
	delete(h.db.Nodes, n.ID)
	if e := h.persist(); e != nil {
		h.db.Nodes[n.ID] = n
		return e
	}
	if e := os.Remove(h.file(n)); e != nil && !errors.Is(e, os.ErrNotExist) {
		log.Print(e)
	}
	h.notifySync()
	return nil
}
func valid(s string) bool {
	return len(s) > 0 && len(s) <= 100 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\r\n\t")
}
func state(p *Point, now int64) string {
	if p == nil {
		return "pending"
	}
	if now-p.At >= 90 {
		return "down"
	}
	if p.CPU >= 90 || p.Memory >= 90 || p.Disk >= 90 {
		return "warn"
	}
	return "ok"
}

type View struct {
	Node
	Origin   string `json:",omitempty"`
	OriginID string `json:",omitempty"`
	State    string
	Trend    []*[3]float64
	Hours    [24]string
}

func view(n *Node, now, span int64) View {
	v := View{Node: *n, State: state(n.Last, now), Trend: make([]*[3]float64, 60)}
	v.History = nil
	var counts [60]int
	for i := range v.Hours {
		start := now - 86400 + int64(i)*3600
		if len(n.History) != 0 && start >= n.History[0].At {
			v.Hours[i] = "down"
		}
	}
	for _, p := range n.History {
		age := now - p.At
		if age < 0 || age >= 86400 {
			continue
		}
		j := 23 - age/3600
		if v.Hours[j] != "warn" {
			v.Hours[j] = state(&p, p.At)
		}
		if age >= span {
			continue
		}
		i := 59 - age*60/span
		if v.Trend[i] == nil {
			v.Trend[i] = &[3]float64{}
		}
		counts[i]++
		for k, x := range []float64{p.CPU, p.Memory, p.Disk} {
			v.Trend[i][k] += x
		}
	}
	for i, pt := range v.Trend {
		if pt != nil {
			for k := range pt {
				pt[k] /= float64(counts[i])
			}
		}
	}
	return v
}
func (h *Hub) snapshot(span int64) any {
	now := time.Now().Unix()
	nodes := make([]View, 0, len(h.db.Nodes))
	for _, n := range h.db.Nodes {
		nodes = append(nodes, view(n, now, span))
	}
	links := h.linkViews(now, span, &nodes)
	return struct {
		Links           []linkView
		Now             int64
		Nodes           []View
		ReportURL       string
		PublicReportURL string
	}{
		Links:           links,
		Now:             now,
		Nodes:           nodes,
		ReportURL:       os.Getenv("PULSE_REPORT_URL"),
		PublicReportURL: os.Getenv("PULSE_PUBLIC_REPORT_URL"),
	}
}
