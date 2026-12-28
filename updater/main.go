// SPDX-License-Identifier: MIT
package main

import (
	"archive/zip"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const repo = "dvkramer/ladybird-windows"
const base = "https://github.com/" + repo + "/releases/"

//go:embed public.pem
var publicPEM []byte
var versionPattern = regexp.MustCompile(`^[0-9]{4}\.[0-9]{1,2}\.[0-9]{1,4}$`)
var hexPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

type manifest struct {
	Schema  string `json:"schema"`
	Repo    string `json:"repo"`
	Arch    string `json:"arch"`
	Version string `json:"version"`
	Asset   string `json:"asset"`
	SHA256  string `json:"sha256"`
}

func version(s string) ([3]int, error) {
	var r [3]int
	if !versionPattern.MatchString(s) {
		return r, errors.New("invalid version")
	}
	for i, p := range strings.Split(s, ".") {
		r[i], _ = strconv.Atoi(p)
	}
	return r, nil
}
func newer(a, b string) bool {
	x, e := version(a)
	y, f := version(b)
	if e != nil || f != nil {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}
func verifyManifest(data, sig, key []byte) (manifest, error) {
	var m manifest
	block, _ := pem.Decode(key)
	if block == nil {
		return m, errors.New("signing key not configured")
	}
	p, e := x509.ParsePKIXPublicKey(block.Bytes)
	if e != nil {
		return m, e
	}
	k, ok := p.(*rsa.PublicKey)
	if !ok || k.N.BitLen() < 3072 {
		return m, errors.New("invalid RSA public key")
	}
	h := sha256.Sum256(data)
	if e = rsa.VerifyPKCS1v15(k, crypto.SHA256, h[:], sig); e != nil {
		return m, e
	}
	if e = json.Unmarshal(data, &m); e != nil {
		return m, e
	}
	if _, e = version(m.Version); e != nil {
		return m, e
	}
	if m.Schema != "1" || m.Repo != repo || m.Arch != "x86_64" || m.Asset != asset(m.Version) || !hexPattern.MatchString(m.SHA256) {
		return m, errors.New("unexpected signed update metadata")
	}
	return m, nil
}
func asset(v string) string { return "ladybird-" + v + "-windows-x86_64-unofficial.zip" }
func fetch(c *http.Client, url string, limit int64, w io.Writer) error {
	req, e := http.NewRequest("GET", url, nil)
	if e != nil {
		return e
	}
	req.Header.Set("User-Agent", "DVK-Ladybird-Windows-Updater/1.0")
	resp, e := c.Do(req)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	n, e := io.Copy(w, io.LimitReader(resp.Body, limit+1))
	if e != nil {
		return e
	}
	if n > limit {
		return errors.New("download exceeded size limit")
	}
	return nil
}
func readSmall(c *http.Client, url string, limit int64) ([]byte, error) {
	var b strings.Builder
	e := fetch(c, url, limit, &b)
	return []byte(b.String()), e
}
func reservedWindowsName(name string) bool {
	stem := strings.ToUpper(strings.SplitN(name, ".", 2)[0])
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	return len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) &&
		stem[3] >= '0' && stem[3] <= '9'
}
func extract(zipPath, dest string) error {
	zr, e := zip.OpenReader(zipPath)
	if e != nil {
		return e
	}
	defer zr.Close()
	var total uint64
	for _, f := range zr.File {
		name := strings.ReplaceAll(f.Name, "\\", "/")
		if filepath.IsAbs(name) || strings.HasPrefix(name, "/") || strings.Contains(name, ":") || strings.Contains(name, "\x00") {
			return errors.New("unsafe archive path")
		}
		for _, p := range strings.Split(name, "/") {
			if p != "" && (p == ".." || p == "." || strings.TrimRight(p, ". ") != p ||
				strings.ContainsAny(p, "<>|?*\"") || reservedWindowsName(p)) {
				return errors.New("unsafe archive path")
			}
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return errors.New("archive contains link")
		}
		if f.UncompressedSize64 > 4<<30-total {
			return errors.New("archive size limit")
		}
		total += f.UncompressedSize64
		target := filepath.Join(dest, filepath.FromSlash(name))
		rel, e := filepath.Rel(dest, target)
		if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return errors.New("archive path escaped")
		}
		if f.FileInfo().IsDir() {
			if e = os.MkdirAll(target, 0755); e != nil {
				return e
			}
			continue
		}
		if e = os.MkdirAll(filepath.Dir(target), 0755); e != nil {
			return e
		}
		in, e := f.Open()
		if e != nil {
			return e
		}
		out, e := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if e != nil {
			in.Close()
			return e
		}
		n, e := io.Copy(out, io.LimitReader(in, int64(f.UncompressedSize64)+1))
		in.Close()
		ce := out.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
		if uint64(n) != f.UncompressedSize64 {
			return errors.New("archive size mismatch")
		}
	}
	return nil
}
func current(root string) (string, error) {
	b, e := os.ReadFile(filepath.Join(root, "current.txt"))
	if e != nil {
		return "", e
	}
	s := strings.TrimSpace(string(b))
	_, e = version(s)
	return s, e
}
func log(root, s string) {
	f, e := os.OpenFile(filepath.Join(root, "update.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if e == nil {
		fmt.Fprintln(f, time.Now().UTC().Format(time.RFC3339), s)
		f.Close()
	}
}
func update(root string) error {
	release, e := acquire()
	if e != nil {
		return e
	}
	if release == nil {
		return nil
	}
	defer release()
	c := &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" {
			return errors.New("non-HTTPS redirect")
		}
		if len(via) > 10 {
			return errors.New("redirect limit")
		}
		return nil
	}}
	return updateFrom(root, c, base, publicPEM)
}

// The endpoint/trust key are dependency-injected solely for integration tests;
// the installed updater always uses its compiled-in production values.
func updateFrom(root string, c *http.Client, baseURL string, key []byte) error {
	marker := filepath.Join(root, "last-check.txt")
	if fi, e := os.Stat(marker); e == nil && time.Since(fi.ModTime()) < 4*time.Hour {
		return nil
	}
	data, e := readSmall(c, baseURL+"latest/download/update.json", 16384)
	if e != nil {
		return e
	}
	sig, e := readSmall(c, baseURL+"latest/download/update.sig", 1024)
	if e != nil {
		return e
	}
	m, e := verifyManifest(data, sig, key)
	if e != nil {
		return e
	}
	old, e := current(root)
	if e != nil {
		return e
	}
	if !newer(m.Version, old) {
		return os.WriteFile(marker, nil, 0644)
	}
	versions := filepath.Join(root, "versions")
	temp, e := os.MkdirTemp(versions, ".update-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(temp)
	z := filepath.Join(temp, "download.zip")
	f, e := os.Create(z)
	if e != nil {
		return e
	}
	hash := sha256.New()
	e = fetch(c, baseURL+"download/"+m.Version+"-windows/"+m.Asset, 2<<30, io.MultiWriter(f, hash))
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if hex.EncodeToString(hash.Sum(nil)) != m.SHA256 {
		return errors.New("update hash mismatch")
	}
	unpack := filepath.Join(temp, "unpacked")
	if e = os.Mkdir(unpack, 0755); e != nil {
		return e
	}
	if e = extract(z, unpack); e != nil {
		return e
	}
	source := filepath.Join(unpack, strings.TrimSuffix(m.Asset, ".zip"))
	if _, e = os.Stat(filepath.Join(source, "bin", "ladybird.exe")); e != nil {
		return e
	}
	if e = activateVersion(root, source, m.Version); e != nil {
		return e
	}
	log(root, "Verified update staged: "+m.Version+" (next launch)")
	return os.WriteFile(marker, nil, 0644)
}

// compareTrees protects crash recovery: never activate a pre-existing directory
// unless its exact contents match the freshly downloaded and verified package.
func treeHashes(root string) (map[string]string, error) {
	out := make(map[string]string)
	e := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			out[rel] = "directory"
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return errors.New("nonregular update file")
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		h := sha256.New()
		if _, err = io.Copy(h, f); err != nil {
			return err
		}
		out[rel] = hex.EncodeToString(h.Sum(nil))
		return nil
	})
	return out, e
}
func activateVersion(root, source, v string) error {
	if _, e := version(v); e != nil {
		return e
	}
	target := filepath.Join(root, "versions", v)
	if _, e := os.Stat(target); os.IsNotExist(e) {
		if e = os.Rename(source, target); e != nil {
			return e
		}
	} else if e != nil {
		return e
	} else {
		a, e := treeHashes(source)
		if e != nil {
			return e
		}
		b, e := treeHashes(target)
		if e != nil {
			return e
		}
		if len(a) != len(b) {
			return errors.New("pre-existing version differs")
		}
		for path, hash := range a {
			if b[path] != hash {
				return errors.New("pre-existing version differs")
			}
		}
	}
	pending, e := os.CreateTemp(root, ".current-")
	if e != nil {
		return e
	}
	defer os.Remove(pending.Name())
	if _, e = pending.WriteString(v); e != nil {
		pending.Close()
		return e
	}
	if e = pending.Sync(); e != nil {
		pending.Close()
		return e
	}
	if e = pending.Close(); e != nil {
		return e
	}
	return replaceFile(pending.Name(), filepath.Join(root, "current.txt"))
}
func run() error {
	self, e := os.Executable()
	if e != nil {
		return e
	}
	root := filepath.Dir(self)
	if len(os.Args) == 2 && os.Args[1] == "--update-worker" {
		if e = update(root); e != nil {
			log(root, "Update deferred: "+e.Error())
		}
		return nil
	}
	v, e := current(root)
	if e != nil {
		return e
	}
	exe := filepath.Join(root, "versions", v, "bin", "ladybird.exe")
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Dir = filepath.Dir(exe)
	if e = cmd.Start(); e != nil {
		return e
	}
	worker := exec.Command(self, "--update-worker")
	_ = worker.Start()
	return nil
}
func main() {
	if e := run(); e != nil {
		reportError(e.Error())
		os.Exit(1)
	}
}
