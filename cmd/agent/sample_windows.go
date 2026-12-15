package main

import (
	"fmt"
	"os"
	"pulsehub/internal/wire"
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
	drive := os.Getenv("SystemDrive")
	if drive == "" {
		drive = "C:"
	}
	path, err := syscall.UTF16PtrFromString(drive + "\\")
	if err != nil {
		return
	}
	var total, free uint64
	r, _, e = kernel.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&free)))
	if r == 0 {
		return m, e
	}
	m.Disk = 100 * (1 - float64(free)/float64(total))
	ticks, _, _ := kernel.NewProc("GetTickCount64").Call()
	m.Uptime = int64(ticks / 1000)
	return
}
