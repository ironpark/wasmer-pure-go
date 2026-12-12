package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

const releaseURL = "https://github.com/wasmerio/wasmer/releases/download"

var versionRE = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// update downloads the release archives of Wasmer version, refreshes
// the embedded, compressed shared libraries and the pinned C headers in
// include, bumps embedded.Version and regenerates the bindings.
func update(version, include, root, pkg string) error {
	if !versionRE.MatchString(version) {
		return fmt.Errorf("version %q is not of the form v7.6.0", version)
	}
	if _, err := exec.LookPath("zstd"); err != nil {
		return errors.New("zstd not found: it compresses the embedded libraries")
	}
	embedded := filepath.Join(root, "embedded")

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)
	for _, p := range platforms {
		wg.Go(func() {
			err := updatePlatform(p, version, embedded, include)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", p.name(), err))
				return
			}
			fmt.Printf("updated %s/%s.zst\n", p.name(), p.lib)
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}

	if err := bumpVersion(filepath.Join(embedded, "embedded.go"), version); err != nil {
		return err
	}
	return generate(include, pkg)
}

func updatePlatform(p platform, version, embedded, include string) error {
	name := fmt.Sprintf("wasmer-%s.tar.gz", p.release)
	// Entries of interest, by path in the archive.
	files := map[string][]byte{}
	keep := func(name string) bool {
		if name == "lib/"+p.lib {
			return true
		}
		return p.name() == headersFrom && strings.HasPrefix(name, "include/") &&
			strings.HasSuffix(name, ".h")
	}
	url := fmt.Sprintf("%s/%s/%s", releaseURL, version, name)
	if p.url != "" {
		url = fmt.Sprintf(p.url, version)
	}
	if err := readTarGz(url, keep, files); err != nil {
		return err
	}

	lib, ok := files["lib/"+p.lib]
	if !ok {
		return fmt.Errorf("%s has no lib/%s", name, p.lib)
	}
	if p.name() == headersFrom {
		if err := writeHeaders(include, files); err != nil {
			return err
		}
	}

	dir := filepath.Join(embedded, p.name())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	compressed := filepath.Join(dir, p.lib+".zst")
	if err := compress(lib, compressed); err != nil {
		return err
	}
	return writeLibFile(p, embedded, compressed)
}

// readTarGz streams the .tar.gz archive at url, a few hundred megabytes for
// a Wasmer release, and reads the regular files keep selects into files.
func readTarGz(url string, keep func(string) bool, files map[string][]byte) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	zr, err := gzip.NewReader(resp.Body)
	if err != nil {
		return err
	}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(path.Clean(h.Name), "./")
		if h.Typeflag == tar.TypeReg && filepath.IsLocal(rel) && keep(rel) {
			if files[rel], err = io.ReadAll(tr); err != nil {
				return err
			}
		}
	}
}

// writeHeaders replaces the include directory with the include/ entries of
// files.
func writeHeaders(include string, files map[string][]byte) error {
	staging, err := os.MkdirTemp(filepath.Dir(include), ".include-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	for name, data := range files {
		rel, ok := strings.CutPrefix(name, "include/")
		if !ok {
			continue
		}
		dst := filepath.Join(staging, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
	}
	if err := os.Chmod(staging, 0o755); err != nil {
		return err
	}
	if err := os.RemoveAll(include); err != nil {
		return err
	}
	return os.Rename(staging, include)
}

// compress compresses lib into dst with the zstd command, which compresses
// the libraries about 12% smaller than github.com/klauspost/compress/zstd
// can. The decoder in load.go allows the 2^27 byte window used.
func compress(lib []byte, dst string) error {
	tmp, err := os.CreateTemp("", "wasmer-lib-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(lib); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	out, err := exec.Command("zstd", "-19", "--long=27", "-q", "-f", tmp.Name(), "-o", dst).CombinedOutput()
	if err != nil {
		return fmt.Errorf("zstd: %w\n%s", err, out)
	}
	return os.Chmod(dst, 0o644)
}

// writeLibFile writes the Go file embedding the compressed library of p.
func writeLibFile(p platform, embedded, compressed string) error {
	data, err := os.ReadFile(compressed)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)

	src := fmt.Sprintf(`// Code generated by go run ./gen update; DO NOT EDIT.

//go:build %s && %s && !wasmer_noembed

package embedded

import _ "embed"

//go:embed %s/%s.zst
var compressed []byte

// digest identifies the embedded library; see Digest.
const digest = %q

// Name is the platform specific file name of the Wasmer shared library.
const Name = %q
`, p.goos, p.goarch, p.name(), p.lib, hex.EncodeToString(sum[:])[:16], p.lib)
	return write(embedded, "lib_"+p.name()+".go", src)
}

var versionDeclRE = regexp.MustCompile(`(?m)^const Version = ".*"$`)

func bumpVersion(file, version string) error {
	src, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if !versionDeclRE.Match(src) {
		return fmt.Errorf("%s declares no Version", file)
	}
	src = versionDeclRE.ReplaceAll(src, []byte(fmt.Sprintf("const Version = %q", version)))
	return os.WriteFile(file, src, 0o644)
}
