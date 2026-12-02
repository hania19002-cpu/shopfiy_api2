//go:build !linux

package main

func raiseNoFileLimit() error {
	return nil
}
