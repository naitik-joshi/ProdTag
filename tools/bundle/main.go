// Command bundle builds the background agent and the helper for one platform
// and compresses them into internal/bundle/bin, where the desktop app embeds
// them. Wails runs it before every build (see preBuildHooks in wails.json).
//
//	go run ./tools/bundle darwin/arm64
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	platform := runtime.GOOS + "/" + runtime.GOARCH
	if len(os.Args) > 1 {
		platform = os.Args[1]
	}
	if err := bundle(platform); err != nil {
		fmt.Fprintln(os.Stderr, "bundle:", err)
		os.Exit(1)
	}
}

func bundle(platform string) error {
	goos, goarch, found := strings.Cut(platform, "/")
	if !found {
		return fmt.Errorf("platform must look like darwin/arm64, got %q", platform)
	}
	root, err := projectRoot()
	if err != nil {
		return err
	}
	version, err := productVersion(root)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "prodtag-bundle")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	bin := filepath.Join(root, "internal", "bundle", "bin")
	for _, name := range []string{"agent", "helper"} {
		arches := []string{goarch}
		if goarch == "universal" {
			arches = []string{"arm64", "amd64"}
		}
		built := []string{}
		for _, arch := range arches {
			output := filepath.Join(work, name+"-"+arch)
			if err := build(root, name, goos, arch, version, output); err != nil {
				return err
			}
			built = append(built, output)
		}
		binary := built[0]
		if len(built) > 1 {
			binary = filepath.Join(work, name)
			if err := run(exec.Command("lipo", append([]string{"-create", "-output", binary}, built...)...)); err != nil {
				return err
			}
			// lipo keeps each half's own signature; this covers the whole file.
			if err := run(exec.Command("codesign", "--force", "--sign", "-", binary)); err != nil {
				return err
			}
		}
		if err := compress(binary, filepath.Join(bin, name+".gz")); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(bin, "version"), []byte(version+"\n"), 0o644)
}

func build(root, name, goos, goarch, version, output string) error {
	ldflags := "-s -w -X ProdTag/internal/core.Version=" + version
	cgo := "0"
	if name == "agent" {
		// Global hotkeys need Cocoa on macOS and X11 on Linux.
		if goos != "windows" {
			cgo = "1"
		} else {
			ldflags += " -H windowsgui" // no console window
		}
	}
	cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags", ldflags, "-o", output, "./cmd/prodtag-"+name)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED="+cgo, "GOFLAGS=", "MACOSX_DEPLOYMENT_TARGET=12.0")
	return run(cmd)
}

func run(cmd *exec.Cmd) error {
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w\n%s", strings.Join(cmd.Args, " "), err, output)
	}
	return nil
}

// compress leaves out times and names, so the same binary always gives the
// same file and the app can tell whether an installed copy is current.
func compress(source, target string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	var packed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&packed, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err := writer.Write(data); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return os.WriteFile(target, packed.Bytes(), 0o644)
}

// productVersion reads the one place the version is written down.
func productVersion(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "wails.json"))
	if err != nil {
		return "", err
	}
	var project struct {
		Info struct {
			ProductVersion string `json:"productVersion"`
		} `json:"info"`
	}
	if err := json.Unmarshal(data, &project); err != nil {
		return "", fmt.Errorf("wails.json: %w", err)
	}
	if project.Info.ProductVersion == "" {
		return "", fmt.Errorf("wails.json has no info.productVersion")
	}
	return project.Info.ProductVersion, nil
}

// projectRoot walks up because Wails runs hooks from build/bin.
func projectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "wails.json")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no wails.json found; run this inside the ProdTag checkout")
		}
		dir = parent
	}
}
