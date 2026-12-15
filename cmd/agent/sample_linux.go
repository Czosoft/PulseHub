package main

import (
	"fmt"
	"os"
	"pulsehub/internal/wire"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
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
	m.Volumes = volumes()
	if len(m.Volumes) == 0 {
		return m, fmt.Errorf("no readable local filesystems")
	}
	var info syscall.Sysinfo_t
	err = syscall.Sysinfo(&info)
	m.Uptime = int64(info.Uptime)
	return
}

func volumes() []wire.Volume {
	// Always probe /, including on systems without a mounted procfs file.
	data, _ := os.ReadFile("/proc/self/mountinfo")
	var out []wire.Volume
	measured := make(map[string]bool)
	for _, path := range mountPaths(string(data)) {
		if measured[path] {
			continue
		}
		var fs syscall.Statfs_t
		if syscall.Statfs(path, &fs) != nil || fs.Blocks == 0 || fs.Bsize <= 0 || fs.Bavail > fs.Blocks {
			continue
		}
		size := uint64(fs.Bsize)
		measured[path] = true
		out = append(out, wire.Volume{Path: path, Total: fs.Blocks * size, Available: fs.Bavail * size})
	}
	return out
}

var unescapeMount = strings.NewReplacer("\\040", " ", "\\134", "\\", "\\011", "\t", "\\012", "\n")

func mountPaths(data string) []string {
	paths := []string{"/"}
	var rootDev string
	// Field 3 is the filesystem device ID. A bind mount shares its ID.
	seen := map[string]int{}
	for _, line := range strings.Split(data, "\n") {
		left, right, ok := strings.Cut(line, " - ")
		if !ok {
			continue
		}
		f, desc := strings.Fields(left), strings.Fields(right)
		if len(f) < 6 || len(desc) < 3 {
			continue
		}
		dev, path, kind, source := f[2], unescapeMount.Replace(f[4]), desc[0], desc[1]
		if path == "/" {
			rootDev = dev
			continue
		}
		if !strings.HasPrefix(path, "/") || len(path) > wire.MaxPathBytes || !utf8.ValidString(path) || strings.ContainsAny(path, "\t\n\r") {
			continue
		}
		// Exclude synthetic, network, loop and container filesystems.
		switch kind {
		case "squashfs", "iso9660", "tmpfs", "devtmpfs", "overlay", "autofs", "nfs", "nfs4", "cifs":
			continue
		case "zfs":
			// ZFS uses dataset names as mount sources.
		default:
			if !strings.HasPrefix(source, "/dev/") || strings.HasPrefix(source, "/dev/loop") {
				continue
			}
		}
		if f[3] != "/" && kind != "btrfs" {
			continue
		}

		if i, ok := seen[dev]; ok {
			if len(path) < len(paths[i]) {
				paths[i] = path
			}
			continue
		}
		seen[dev] = len(paths)
		paths = append(paths, path)
	}
	if i, ok := seen[rootDev]; ok {
		paths = append(paths[:i], paths[i+1:]...)
	}
	return paths
}
