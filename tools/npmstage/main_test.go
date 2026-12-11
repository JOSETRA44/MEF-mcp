package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const testPkg = `{
  "name": "mef-mcp",
  "version": "1.2.3",
  "description": "MEF tools",
  "license": "MIT",
  "repository": {"type": "git", "url": "git+https://github.com/JOSETRA44/mef-mcp.git", "directory": "npm"},
  "bin": {"mef-mcp": "bin/mef-mcp.js", "mef": "bin/mef.js"},
  "optionalDependencies": {
    "@josetra/mef-mcp-linux-x64": "1.2.3",
    "@josetra/mef-mcp-darwin-arm64": "1.2.3",
    "@josetra/mef-mcp-win32-x64": "1.2.3"
  }
}`

func tarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for name, body := range files {
		// Mode 0644 on purpose: staging must not depend on the archive mode.
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte(body))
	}
	tw.Close()
	zw.Close()
	return buf.Bytes()
}

func zipOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	zw.Close()
	return buf.Bytes()
}

// fixture lays out a repo (npm/, README.md, LICENSE) and a GoReleaser dist/
// with one archive per platform of testPkg.
func fixture(t *testing.T, archiveVersion string) config {
	t.Helper()
	root := t.TempDir()
	write := func(rel string, b []byte) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("npm/package.json", []byte(testPkg))
	write("npm/bin/launch.js", []byte("// launcher"))
	write("npm/bin/mef-mcp.js", []byte("require('./launch')('mef-mcp');"))
	write("npm/bin/mef.js", []byte("require('./launch')('mef');"))
	write("README.md", []byte("# readme"))
	write("LICENSE", []byte("MIT License"))
	var sums strings.Builder
	add := func(name string, b []byte) {
		write("dist/"+name, b)
		h := sha256.Sum256(b)
		fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(h[:]), name)
	}
	for _, target := range []string{"linux_amd64", "darwin_arm64"} {
		add(fmt.Sprintf("mef-mcp_%s_%s.tar.gz", archiveVersion, target), tarGz(t, map[string]string{
			"mef": "mef " + target, "mef-mcp": "mef-mcp " + target, "README.md": "x", "LICENSE": "x",
		}))
	}
	add(fmt.Sprintf("mef-mcp_%s_windows_amd64.zip", archiveVersion), zipOf(t, map[string]string{
		"mef.exe": "mef windows", "mef-mcp.exe": "mef-mcp windows", "README.md": "x",
	}))
	write("dist/checksums.txt", []byte(sums.String()))
	return config{
		Dist: filepath.Join(root, "dist"), NPM: filepath.Join(root, "npm"), Out: filepath.Join(root, "dist", "npm"),
		Version: "1.2.3", ArchiveVersion: archiveVersion, Project: "mef-mcp",
		Readme: filepath.Join(root, "README.md"), License: filepath.Join(root, "LICENSE"),
	}
}

func TestStagesEveryPackage(t *testing.T) {
	c := fixture(t, "1.2.3")
	dirs, err := run(c)
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 4 {
		t.Fatalf("staged %v", dirs)
	}
	for _, rel := range []string{"mef-mcp/package.json", "mef-mcp/bin/launch.js", "mef-mcp/bin/mef.js", "mef-mcp/README.md", "mef-mcp/LICENSE"} {
		if _, err := os.Stat(filepath.Join(c.Out, rel)); err != nil {
			t.Errorf("main package: %v", err)
		}
	}
	cases := []struct{ dir, name, os, cpu, exe, body string }{
		{"linux-x64", "@josetra/mef-mcp-linux-x64", "linux", "x64", "", "linux_amd64"},
		{"darwin-arm64", "@josetra/mef-mcp-darwin-arm64", "darwin", "arm64", "", "darwin_arm64"},
		{"win32-x64", "@josetra/mef-mcp-win32-x64", "win32", "x64", ".exe", "windows"},
	}
	for _, k := range cases {
		var pm platformManifest
		b, err := os.ReadFile(filepath.Join(c.Out, k.dir, "package.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, &pm); err != nil {
			t.Fatal(err)
		}
		if pm.Name != k.name || pm.Version != "1.2.3" || pm.OS[0] != k.os || pm.CPU[0] != k.cpu || pm.License != "MIT" {
			t.Errorf("%s manifest: %+v", k.dir, pm)
		}
		for _, bin := range binaries {
			p := filepath.Join(c.Out, k.dir, "bin", bin+k.exe)
			got, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != bin+" "+k.body {
				t.Errorf("%s: wrong binary %q", p, got)
			}
			// The regression behind this tool: 0.2.0 shipped 0644 binaries.
			if st, _ := os.Stat(p); runtime.GOOS != "windows" && st.Mode().Perm() != 0o755 {
				t.Errorf("%s: mode %v, want 0755", p, st.Mode().Perm())
			}
		}
		for _, f := range []string{"package.json", "README.md", "LICENSE"} {
			st, err := os.Stat(filepath.Join(c.Out, k.dir, f))
			if err != nil {
				t.Error(err)
				continue
			}
			// Independent of the umask of whoever stages the release.
			if runtime.GOOS != "windows" && st.Mode().Perm() != 0o644 {
				t.Errorf("%s/%s: mode %v, want 0644", k.dir, f, st.Mode().Perm())
			}
		}
	}
}

func TestSnapshotArchivesStageUnderTheNPMVersion(t *testing.T) {
	c := fixture(t, "0.0.0-SNAPSHOT-abc1234")
	if _, err := run(c); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(c.Out, "linux-x64", "package.json"))
	if !strings.Contains(string(b), `"version": "1.2.3"`) {
		t.Fatalf("platform version: %s", b)
	}
}

func TestRefusesInconsistentInputs(t *testing.T) {
	cases := []struct {
		name, want string
		mutate     func(c *config)
	}{
		{"version differs from npm/package.json", "!= release version", func(c *config) { c.Version, c.ArchiveVersion = "9.9.9", "1.2.3" }},
		{"tampered archive", "SHA-256 does not match", func(c *config) {
			p := filepath.Join(c.Dist, "mef-mcp_1.2.3_linux_amd64.tar.gz")
			b, _ := os.ReadFile(p)
			os.WriteFile(p, append(b, 0), 0o644)
		}},
		{"archive missing from checksums", "not listed in checksums.txt", func(c *config) {
			os.WriteFile(filepath.Join(c.Dist, "checksums.txt"), nil, 0o644)
		}},
		{"output already exists", "already exists", func(c *config) { os.MkdirAll(c.Out, 0o755) }},
		{"bin script missing", "not in", func(c *config) { os.Remove(filepath.Join(c.NPM, "bin", "mef.js")) }},
		{"dependency pinned elsewhere", "pinned to 1.2.2", func(c *config) {
			p := filepath.Join(c.NPM, "package.json")
			b, _ := os.ReadFile(p)
			os.WriteFile(p, []byte(strings.Replace(string(b), `"@josetra/mef-mcp-win32-x64": "1.2.3"`, `"@josetra/mef-mcp-win32-x64": "1.2.2"`, 1)), 0o644)
		}},
		{"mixed scopes", "mix prefixes", func(c *config) {
			p := filepath.Join(c.NPM, "package.json")
			b, _ := os.ReadFile(p)
			os.WriteFile(p, []byte(strings.Replace(string(b), `@josetra/mef-mcp-win32-x64`, `@josetra44/mef-mcp-win32-x64`, 1)), 0o644)
		}},
	}
	for _, k := range cases {
		t.Run(k.name, func(t *testing.T) {
			c := fixture(t, "1.2.3")
			k.mutate(&c)
			_, err := run(c)
			if err == nil || !strings.Contains(err.Error(), k.want) {
				t.Fatalf("got %v, want an error containing %q", err, k.want)
			}
		})
	}
}

// The real manifest must name exactly the six targets .goreleaser.yaml builds
// (windows, linux, darwin × amd64, arm64) under the launcher's prefix.
func TestRepositoryManifestPlatforms(t *testing.T) {
	m, _, err := readManifest(filepath.Join("..", "..", "npm", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	plats, prefix, err := platforms(m)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, p := range plats {
		got[p.GOOS+"/"+p.GOARCH] = true
	}
	for _, goos := range []string{"windows", "linux", "darwin"} {
		for _, goarch := range []string{"amd64", "arm64"} {
			if !got[goos+"/"+goarch] {
				t.Errorf("no npm package for %s/%s", goos, goarch)
			}
		}
	}
	if len(plats) != 6 {
		t.Errorf("%d platform packages, want 6", len(plats))
	}
	launcher, err := os.ReadFile(filepath.Join("..", "..", "npm", "bin", "launch.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(launcher), "`"+prefix+"-${process.platform}-${process.arch}`") {
		t.Errorf("launch.js does not resolve %s-<platform>-<arch>", prefix)
	}
}
