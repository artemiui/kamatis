//go:build !windows

package main

func notify(title, body string) error { return nil }
