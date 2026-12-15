package main

import (
	"fmt"
	"os"
	"pulsehub/internal/wire"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")

func cpu() (uint64, uint64, error) {
	var idle, k, u uint64
	r, _, e := kernel.NewProc("GetSystemTimes").Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	if r == 0 {
		return 0, 0, e
	}
	return k + u, idle, nil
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
	var mem struct {
		Size, Load  uint32
		Total, Free uint64
		Rest        [5]uint64
	}
	mem.Size = uint32(unsafe.Sizeof(mem))
	r, _, e := kernel.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&mem)))
	if r == 0 {
		return m, e
	}
	m.Memory = 100 * (1 - float64(mem.Free)/float64(mem.Total))
	m.Volumes = volumes()
	// Standard installations keep the v1.1.0 report format.
	if drive := strings.ToUpper(os.Getenv("SystemDrive")); drive != "" && drive != "C:" {
		m.SystemDrive = drive
	}
	if len(m.Volumes) == 0 {
		return m, fmt.Errorf("no readable fixed drives")
	}
	ticks, _, _ := kernel.NewProc("GetTickCount64").Call()
	m.Uptime = int64(ticks / 1000)
	return
}

func volumes() []wire.Volume {
	mask, _, _ := kernel.NewProc("GetLogicalDrives").Call()
	driveType := kernel.NewProc("GetDriveTypeW")
	space := kernel.NewProc("GetDiskFreeSpaceExW")
	const fixed = 3
	var out []wire.Volume
	for i := 0; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		name := string(rune('A'+i)) + ":"
		path, _ := syscall.UTF16PtrFromString(name + "\\")
		kind, _, _ := driveType.Call(uintptr(unsafe.Pointer(path)))
		if kind != fixed {
			continue
		}
		v := wire.Volume{Path: name}
		ok, _, _ := space.Call(uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(&v.Available)), uintptr(unsafe.Pointer(&v.Total)), 0)
		if ok != 0 && v.Total > 0 && v.Available <= v.Total {
			out = append(out, v)
		}
	}
	return out
}
