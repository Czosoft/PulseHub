//go:build !linux

package main

import "errors"

func prepareDataDir(string) error {
	return errors.New("Docker data initialization requires Linux")
}
