// Package bundle carries the background agent and the helper inside the
// desktop app. `wails build` fills bin/ by running tools/bundle first; in a
// development run it is empty.
package bundle

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed all:bin
var files embed.FS

// Files holds agent.gz and helper.gz when they were built.
func Files() fs.FS {
	bin, err := fs.Sub(files, "bin")
	if err != nil {
		panic(err) // only possible if the embed path above is wrong
	}
	return bin
}

// Version is the version the binaries were built for, or "dev".
func Version() string {
	data, err := files.ReadFile("bin/version")
	if err != nil {
		return "dev"
	}
	return strings.TrimSpace(string(data))
}
