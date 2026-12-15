package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
)

// Only the one-shot Compose service runs this, with CAP_CHOWN and no network.
func prepareDataDir(path string) error {
	const uid = 10001
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s must be a directory", path)
	}
	owner := info.Sys().(*syscall.Stat_t).Uid
	if owner == uid {
		return nil
	}
	if owner != 0 {
		return fmt.Errorf("data/ belongs to UID %d; check the directory before assigning it to UID %d", owner, uid)
	}
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	if _, err = dir.Readdirnames(1); err == nil {
		return errors.New("refusing to change ownership of non-empty root-owned data/; check the mount and permissions")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	if err := dir.Chmod(0700); err != nil {
		return err
	}
	return dir.Chown(uid, uid)
}
