package main

import (
	"fmt"
	"os"
	"pulsehub/internal/wire"
	"strings"
	"syscall"
	"time"
)

func cpu() (uint64, uint64, error) {
	b, e := os.ReadFile("/proc/stat")
	if e != nil {
		return 0, 0, e
	}
	var u, n, s, idle, wait, irq, soft, steal uint64
	_, e = fmt.Sscanf(string(b), "cpu %d %d %d %d %d %d %d %d", &u, &n, &s, &idle, &wait, &irq, &soft, &steal)
	return u + n + s + idle + wait + irq + soft + steal, idle + wait, e
}
func sample() (m wire.Metrics, err error) {
	a, b, err := cpu()
	if err != nil {
		return
	}
	time.Sleep(time.Second)
	c, d, err := cpu()
	if err != nil {
		return
	}
	if c <= a || d < b || d-b > c-a {
		return m, fmt.Errorf("bad CPU counters")
	}
	m.CPU = 100 * (1 - float64(d-b)/float64(c-a))
	mem, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return
	}
	var total, avail uint64
	for _, l := range strings.Split(string(mem), "\n") {
		fmt.Sscanf(l, "MemTotal: %d", &total)
		fmt.Sscanf(l, "MemAvailable: %d", &avail)
	}
	if total == 0 || !strings.Contains(string(mem), "MemAvailable:") {
		return m, fmt.Errorf("missing memory statistics")
	}
	m.Memory = 100 * (1 - float64(avail)/float64(total))
	var fs syscall.Statfs_t
	if err = syscall.Statfs("/", &fs); err != nil {
		return
	}
	if fs.Blocks == 0 {
		return m, fmt.Errorf("no root filesystem")
	}
	m.Disk = 100 * (1 - float64(fs.Bfree)/float64(fs.Blocks))
	var info syscall.Sysinfo_t
	err = syscall.Sysinfo(&info)
	m.Uptime = int64(info.Uptime)
	return
}
