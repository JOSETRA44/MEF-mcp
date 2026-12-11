// Command npmstage assembles the npm packages of a release from the archives
// GoReleaser produced, so what npm ships is byte-for-byte the binaries of the
// GitHub release instead of a separate local build.
//
//	go run ./tools/npmstage -version 0.2.1
//
// It reads dist/checksums.txt, verifies the SHA-256 of every archive it uses,
// and writes into -out (which must not exist yet):
//
//	mef-mcp/           the main package: npm/package.json, npm/bin/*.js, README.md, LICENSE
//	<os>-<cpu>/        one package per optionalDependency of npm/package.json,
//	                   holding bin/mef and bin/mef-mcp with mode 0755
//
// The set of platform packages comes from npm/package.json, the one place the
// launcher's package names are declared; an archive missing for any of them is
// an error rather than a silently smaller release. Publishing is left to the
// caller (`npm publish <dir>`).
package main

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// binaries are the executables every archive and platform package carry.
var binaries = []string{"mef", "mef-mcp"}

type config struct {
	Dist           string // GoReleaser output: archives and checksums.txt
	NPM            string // sources of the main package
	Out            string
	Version        string // version being published to npm
	ArchiveVersion string // version in the archive names; differs only in snapshot dry runs
	Project        string // GoReleaser project_name, the archive prefix
	Readme         string
	License        string
}

func main() {
	var c config
	flag.StringVar(&c.Dist, "dist", "dist", "GoReleaser output directory (archives and checksums.txt)")
	flag.StringVar(&c.NPM, "npm", "npm", "directory with the main package sources")
	flag.StringVar(&c.Out, "out", filepath.Join("dist", "npm"), "output directory; must not exist")
	flag.StringVar(&c.Version, "version", "", "npm version to stage, e.g. 0.2.1 (required)")
	flag.StringVar(&c.ArchiveVersion, "archive-version", "", "version in the archive names (default: -version)")
	flag.StringVar(&c.Project, "project", "mef-mcp", "GoReleaser project_name")
	flag.StringVar(&c.Readme, "readme", "README.md", "README copied into the main package")
	flag.StringVar(&c.License, "license", "LICENSE", "LICENSE copied into every package")
	flag.Parse()
	if c.ArchiveVersion == "" {
		c.ArchiveVersion = c.Version
	}
	dirs, err := run(c)
	if err != nil {
		fmt.Fprintln(os.Stderr, "npmstage:", err)
		os.Exit(1)
	}
	for _, d := range dirs {
		fmt.Println(d)
	}
}

// manifest is the subset of npm/package.json the staging depends on.
type manifest struct {
	Name                 string            `json:"name"`
	Version              string            `json:"version"`
	Description          string            `json:"description"`
	License              string            `json:"license"`
	Repository           json.RawMessage   `json:"repository"`
	Bin                  map[string]string `json:"bin"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
}

// platform is one npm platform package and the GoReleaser target it maps to.
type platform struct {
	Package string // @scope/mef-mcp-linux-x64
	OS, CPU string // npm names: linux, x64
	GOOS    string
	GOARCH  string
}

var (
	npmToGOOS   = map[string]string{"linux": "linux", "darwin": "darwin", "win32": "windows"}
	npmToGOARCH = map[string]string{"x64": "amd64", "arm64": "arm64"}
	platformRe  = regexp.MustCompile(`^(@[a-z0-9-]+/[a-z0-9-]+)-([a-z0-9]+)-([a-z0-9]+)$`)
)

// platforms derives the platform packages from optionalDependencies. They
// must share one prefix (the launcher resolves `${prefix}-${platform}-${arch}`)
// and name only targets GoReleaser builds.
func platforms(m manifest) ([]platform, string, error) {
	var out []platform
	prefix := ""
	for name := range m.OptionalDependencies {
		g := platformRe.FindStringSubmatch(name)
		if g == nil {
			return nil, "", fmt.Errorf("optionalDependency %q is not <scope>/<name>-<os>-<cpu>", name)
		}
		goos, okOS := npmToGOOS[g[2]]
		goarch, okArch := npmToGOARCH[g[3]]
		if !okOS || !okArch {
			return nil, "", fmt.Errorf("optionalDependency %q: unsupported platform %s-%s", name, g[2], g[3])
		}
		if prefix != "" && g[1] != prefix {
			return nil, "", fmt.Errorf("optionalDependencies mix prefixes %q and %q", prefix, g[1])
		}
		prefix = g[1]
		out = append(out, platform{Package: name, OS: g[2], CPU: g[3], GOOS: goos, GOARCH: goarch})
	}
	if len(out) == 0 {
		return nil, "", errors.New("npm/package.json has no optionalDependencies: nothing would carry the binaries")
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Package < out[j].Package })
	return out, prefix, nil
}

func readManifest(path string) (manifest, []byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return manifest{}, nil, err
	}
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return manifest{}, nil, fmt.Errorf("%s: %w", path, err)
	}
	return m, raw, nil
}

// checkVersions refuses to stage a manifest that disagrees with the release:
// npm would otherwise publish a main package pointing at other binaries.
func checkVersions(m manifest, version string) error {
	if version == "" {
		return errors.New("-version is required")
	}
	if m.Version != version {
		return fmt.Errorf("npm/package.json version %s != release version %s", m.Version, version)
	}
	for name, v := range m.OptionalDependencies {
		if v != version {
			return fmt.Errorf("optionalDependency %s pinned to %s, want %s", name, v, version)
		}
	}
	return nil
}

func readChecksums(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sums := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 2 {
			sums[fields[1]] = strings.ToLower(fields[0])
		}
	}
	return sums, sc.Err()
}

func run(c config) ([]string, error) {
	m, raw, err := readManifest(filepath.Join(c.NPM, "package.json"))
	if err != nil {
		return nil, err
	}
	if err := checkVersions(m, c.Version); err != nil {
		return nil, err
	}
	plats, _, err := platforms(m)
	if err != nil {
		return nil, err
	}
	sums, err := readChecksums(filepath.Join(c.Dist, "checksums.txt"))
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(c.Out); err == nil {
		return nil, fmt.Errorf("%s already exists; remove it first", c.Out)
	}

	var dirs []string
	mainDir := filepath.Join(c.Out, m.Name)
	if err := stageMain(c, m, raw, mainDir); err != nil {
		return nil, err
	}
	dirs = append(dirs, mainDir)
	for _, p := range plats {
		dir := filepath.Join(c.Out, p.OS+"-"+p.CPU)
		if err := stagePlatform(c, m, p, sums, dir); err != nil {
			return nil, fmt.Errorf("%s: %w", p.Package, err)
		}
		dirs = append(dirs, dir)
	}
	return dirs, nil
}

func stageMain(c config, m manifest, raw []byte, dir string) error {
	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o755); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, "package.json"), raw, 0o644); err != nil {
		return err
	}
	scripts, err := filepath.Glob(filepath.Join(c.NPM, "bin", "*.js"))
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for _, s := range scripts {
		if err := copyFile(s, filepath.Join(dir, "bin", filepath.Base(s)), 0o755); err != nil {
			return err
		}
		have["bin/"+filepath.Base(s)] = true
	}
	for name, target := range m.Bin {
		if !have[strings.TrimPrefix(target, "./")] {
			return fmt.Errorf("bin %q points at %s, which is not in %s/bin", name, target, c.NPM)
		}
	}
	if err := copyFile(c.Readme, filepath.Join(dir, "README.md"), 0o644); err != nil {
		return err
	}
	return copyFile(c.License, filepath.Join(dir, "LICENSE"), 0o644)
}

// platformManifest mirrors the layout of the 0.2.0 platform packages; field
// order is fixed so the staged output is reproducible.
type platformManifest struct {
	Name          string            `json:"name"`
	Version       string            `json:"version"`
	Description   string            `json:"description"`
	License       string            `json:"license"`
	Repository    json.RawMessage   `json:"repository,omitempty"`
	OS            []string          `json:"os"`
	CPU           []string          `json:"cpu"`
	Files         []string          `json:"files"`
	PublishConfig map[string]string `json:"publishConfig"`
}

func stagePlatform(c config, m manifest, p platform, sums map[string]string, dir string) error {
	ext := ".tar.gz"
	if p.GOOS == "windows" {
		ext = ".zip"
	}
	archive := fmt.Sprintf("%s_%s_%s_%s%s", c.Project, c.ArchiveVersion, p.GOOS, p.GOARCH, ext)
	want, ok := sums[archive]
	if !ok {
		return fmt.Errorf("%s is not listed in checksums.txt", archive)
	}
	data, err := os.ReadFile(filepath.Join(c.Dist, archive))
	if err != nil {
		return err
	}
	if got := sha256.Sum256(data); hex.EncodeToString(got[:]) != want {
		return fmt.Errorf("%s: SHA-256 does not match checksums.txt", archive)
	}

	exe := ""
	if p.GOOS == "windows" {
		exe = ".exe"
	}
	wanted := map[string]bool{}
	for _, b := range binaries {
		wanted[b+exe] = true
	}
	var files map[string][]byte
	if ext == ".zip" {
		files, err = fromZip(data, wanted)
	} else {
		files, err = fromTarGz(data, wanted)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", archive, err)
	}

	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o755); err != nil {
		return err
	}
	for name := range wanted {
		b, ok := files[name]
		if !ok {
			return fmt.Errorf("%s has no %s at its root", archive, name)
		}
		// 0755 explicitly: npm installs a dependency's files with the mode
		// recorded in its tarball, and the launcher spawns these directly.
		if err := writeFile(filepath.Join(dir, "bin", name), b, 0o755); err != nil {
			return err
		}
	}

	pm := platformManifest{
		Name:          p.Package,
		Version:       c.Version,
		Description:   fmt.Sprintf("%s (%s-%s binaries)", m.Description, p.OS, p.CPU),
		License:       m.License,
		Repository:    m.Repository,
		OS:            []string{p.OS},
		CPU:           []string{p.CPU},
		Files:         []string{"bin/", "LICENSE", "README.md"},
		PublishConfig: map[string]string{"access": "public"},
	}
	b, err := json.MarshalIndent(pm, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, "package.json"), append(b, '\n'), 0o644); err != nil {
		return err
	}
	readme := fmt.Sprintf("# %s (%s-%s)\n\nPlatform binaries for %s %s. Install `npm install -g %s` instead of this internal package.\n",
		m.Name, p.OS, p.CPU, m.Name, c.Version, m.Name)
	if err := writeFile(filepath.Join(dir, "README.md"), []byte(readme), 0o644); err != nil {
		return err
	}
	return copyFile(c.License, filepath.Join(dir, "LICENSE"), 0o644)
}

// fromTarGz returns the wanted regular files found at the archive root. Only
// exact root-level names are taken, so no entry path is ever joined onto the
// output directory.
func fromTarGz(data []byte, wanted map[string]bool) (map[string][]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	tr := tar.NewReader(zr)
	out := map[string][]byte{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg || !wanted[h.Name] {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		out[h.Name] = b
	}
}

func fromZip(data []byte, wanted map[string]bool) (map[string][]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || !wanted[f.Name] {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		out[f.Name] = b
	}
	return out, nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return writeFile(dst, b, mode)
}

// writeFile sets the mode explicitly: os.WriteFile applies the umask of
// whoever runs the staging, and npm records that mode in the tarball. A
// restrictive umask (007) would otherwise ship a package.json that other
// users of a global install cannot read.
func writeFile(path string, b []byte, mode os.FileMode) error {
	if err := os.WriteFile(path, b, mode); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}
