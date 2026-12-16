//go:build !windows

package main

func exclusiveConsole() bool { return false }

func hasConsole() bool { return true }

func showErrorBox(title, msg string) {}
