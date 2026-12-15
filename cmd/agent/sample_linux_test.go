package main

import (
	"slices"
	"testing"
)

func TestMountPaths(t *testing.T) {
	paths := mountPaths(`1 0 8:1 / / rw shared:1 - ext4 /dev/sda1 rw
2 1 253:0 / /data rw - xfs /dev/mapper/vg-data rw
3 1 253:0 / /mnt/alias rw - xfs /dev/mapper/vg-data rw
4 1 253:0 /subdir /bind rw - xfs /dev/mapper/vg-data rw
5 1 8:3 / /large\040disk rw - ext4 /dev/sdc1 rw
6 1 0:5 / /run rw - tmpfs tmpfs rw
7 1 7:1 / /snap/app ro - squashfs /dev/loop1 ro
8 1 0:8 / /net rw - nfs server:/shared rw
9 1 0:9 / /var/lib/docker/merged rw - overlay overlay rw
10 1 0:10 /@backup /backup rw - btrfs /dev/sdd1 rw
11 1 8:1 / /alternate rw - ext4 /dev/sda1 rw
12 1 0:12 / /pool rw - zfs pool rw`)
	if !slices.Equal(paths, []string{"/", "/data", "/large disk", "/backup", "/pool"}) {
		t.Fatalf("unexpected mounts: %q", paths)
	}
}
