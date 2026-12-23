// Command candleshim is Candle.exe in Go Stonks's Windows builds. Go Stonks was
// Candle up to 0.6.1: that version's updater puts Go Stonks.exe beside
// Candle.exe and starts Candle.exe again, and so do the shortcuts its users
// made. This starts Go Stonks.exe instead. Build it before mygo build:
//
//	GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o resources/windows-amd64/Candle.exe ./cmd/candleshim
package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	exe, err := os.Executable()
	if err != nil {
		os.Exit(1)
	}
	cmd := exec.Command(filepath.Join(filepath.Dir(exe), "Go Stonks.exe"), os.Args[1:]...)
	if err := cmd.Start(); err != nil {
		os.Exit(1)
	}
}
