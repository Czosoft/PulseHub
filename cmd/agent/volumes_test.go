package main

import (
	"pulsehub/internal/wire"
	"testing"
)

func TestLocalVolumes(t *testing.T) {
	m := wire.Metrics{Volumes: volumes()}
	if len(m.Volumes) == 0 {
		t.Fatal("no local disks")
	}
	if err := m.SummarizeVolumes(); err != nil {
		t.Fatal(err)
	}
	t.Logf("read %d local volumes", len(m.Volumes))
}
