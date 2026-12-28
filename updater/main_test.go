package main

import (
	"archive/zip"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	if !newer("2026.52.1", "2026.52.0") || !newer("2027.1.0", "2026.52.1") || newer("2026.52.1", "2026.52.1") || newer("../2027.1.0", "2026.52.1") {
		t.Fatal("version order")
	}
}
func TestManifest(t *testing.T) {
	key, e := rsa.GenerateKey(rand.Reader, 3072)
	if e != nil {
		t.Fatal(e)
	}
	pk, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	pub := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pk})
	m := manifest{"1", repo, "x86_64", "2026.52.1", asset("2026.52.1"), strings.Repeat("a", 64)}
	data, _ := json.Marshal(m)
	h := sha256.Sum256(data)
	sig, e := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, h[:])
	if e != nil {
		t.Fatal(e)
	}
	if got, e := verifyManifest(data, sig, pub); e != nil || got.Version != m.Version {
		t.Fatal(got, e)
	}
	data[0] ^= 1
	if _, e = verifyManifest(data, sig, pub); e == nil {
		t.Fatal("tampering accepted")
	}
	m.Repo = "other/project"
	data, _ = json.Marshal(m)
	h = sha256.Sum256(data)
	sig, _ = rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, h[:])
	if _, e = verifyManifest(data, sig, pub); e == nil {
		t.Fatal("wrong repo accepted")
	}
}
func makeZip(t *testing.T, name string) string {
	p := filepath.Join(t.TempDir(), "sample.zip")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	w, e := z.Create(name)
	if e != nil {
		t.Fatal(e)
	}
	w.Write([]byte("test"))
	z.Close()
	f.Close()
	return p
}
func TestArchive(t *testing.T) {
	out := t.TempDir()
	if e := extract(makeZip(t, "package/bin/ladybird.exe"), out); e != nil {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(filepath.Join(out, "package/bin/ladybird.exe")); e != nil || string(b) != "test" {
		t.Fatal(b, e)
	}
	for _, x := range []string{"../escape", "package/../../escape", "C:/escape", "..\\escape", "package/NUL", "package/COM1.txt", "package/name. ", "package/name?"} {
		if e := extract(makeZip(t, x), t.TempDir()); e == nil {
			t.Fatal("accepted traversal", x)
		}
	}
}

func TestActivateVersion(t *testing.T) {
	root := t.TempDir()
	if e := os.Mkdir(filepath.Join(root, "versions"), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "current.txt"), []byte("2026.51.0"), 0644); e != nil {
		t.Fatal(e)
	}
	makePackage := func(data string) string {
		path := t.TempDir()
		if e := os.Mkdir(filepath.Join(path, "bin"), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(path, "bin", "ladybird.exe"), []byte(data), 0644); e != nil {
			t.Fatal(e)
		}
		return path
	}
	// Re-create the state after a crash between moving the package and setting the pointer.
	staged := makePackage("verified")
	if e := os.Rename(staged, filepath.Join(root, "versions", "2026.52.1")); e != nil {
		t.Fatal(e)
	}
	if e := activateVersion(root, makePackage("tampered"), "2026.52.1"); e == nil {
		t.Fatal("mismatched recovery accepted")
	}
	if v, e := current(root); e != nil || v != "2026.51.0" {
		t.Fatal(v, e)
	}
	if e := activateVersion(root, makePackage("verified"), "2026.52.1"); e != nil {
		t.Fatal(e)
	}
	if v, e := current(root); e != nil || v != "2026.52.1" {
		t.Fatal(v, e)
	}
	if e := activateVersion(root, makePackage("verified new"), "2027.1.0"); e != nil {
		t.Fatal(e)
	}
	if v, e := current(root); e != nil || v != "2027.1.0" {
		t.Fatal(v, e)
	}
}

func TestSignedUpdateEndToEnd(t *testing.T) {
	v := "2026.52.1"
	zpath := os.Getenv("LADYBIRD_TEST_ZIP")
	if zpath == "" {
		zpath = makeZip(t, strings.TrimSuffix(asset(v), ".zip")+"/bin/ladybird.exe")
	} else {
		v = strings.TrimSuffix(strings.TrimPrefix(filepath.Base(zpath), "ladybird-"), "-windows-x86_64-unofficial.zip")
		if _, err := version(v); err != nil {
			t.Fatal(err)
		}
	}
	key, err := rsa.GenerateKey(rand.Reader, 3072)
	if err != nil {
		t.Fatal(err)
	}
	pk, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	pub := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pk})
	f, err := os.Open(zpath)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.New()
	if _, err = io.Copy(digest, f); err != nil {
		t.Fatal(err)
	}
	f.Close()
	m := manifest{"1", repo, "x86_64", v, asset(v), hex.EncodeToString(digest.Sum(nil))}
	payload, _ := json.Marshal(m)
	sum := sha256.Sum256(payload)
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}

	corruptArchive := true
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest/download/update.json":
			w.Write(payload)
		case "/latest/download/update.sig":
			w.Write(sig)
		case "/download/" + v + "-windows/" + asset(v):
			if corruptArchive {
				w.Write([]byte("corrupted archive"))
			} else {
				http.ServeFile(w, r, zpath)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	root := t.TempDir()
	oldDir := filepath.Join(root, "versions", "2000.1.0", "bin")
	if err = os.MkdirAll(oldDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(oldDir, "ladybird.exe"), []byte("previous browser"), 0644); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, "current.txt"), []byte("2000.1.0"), 0644); err != nil {
		t.Fatal(err)
	}
	profile := filepath.Join(t.TempDir(), "profile-sentinel")
	if err = os.WriteFile(profile, []byte("profile data"), 0644); err != nil {
		t.Fatal(err)
	}
	if err = updateFrom(root, server.Client(), server.URL+"/", pub); err == nil {
		t.Fatal("corrupted download activated")
	}
	if old, err := current(root); err != nil || old != "2000.1.0" {
		t.Fatal(old, err)
	}
	corruptArchive = false
	if err = updateFrom(root, server.Client(), server.URL+"/", pub); err != nil {
		t.Fatal(err)
	}
	if active, err := current(root); err != nil || active != v {
		t.Fatal(active, err)
	}
	if _, err = os.Stat(filepath.Join(root, "versions", v, "bin", "ladybird.exe")); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(oldDir, "ladybird.exe")); err != nil || string(b) != "previous browser" {
		t.Fatal("previous version was modified", err)
	}
	if b, err := os.ReadFile(profile); err != nil || string(b) != "profile data" {
		t.Fatal("separate profile data was modified", err)
	}
}
