package main

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

// pack builds a one-asset package, asset before pathname.
func pack(t *testing.T, name string) string {
	src := filepath.Join(t.TempDir(), "p.unitypackage")
	f, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	defer gz.Close()
	tw := tar.NewWriter(gz)
	defer tw.Close()
	for _, e := range [][2]string{{"./abc/asset", "data"}, {"./abc/pathname", name + "\n00"}} {
		tw.WriteHeader(&tar.Header{Name: e[0], Mode: 0o644, Size: int64(len(e[1]))})
		tw.Write([]byte(e[1]))
	}
	return src
}

func TestUnpack(t *testing.T) {
	out := t.TempDir()
	n, err := unpack(pack(t, "Assets/Audio/hit.wav"), out)
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if b, err := os.ReadFile(filepath.Join(out, "Assets", "Audio", "hit.wav")); err != nil || string(b) != "data" {
		t.Fatal(string(b), err)
	}
	if left, _ := os.ReadDir(out); len(left) != 1 {
		t.Fatal("staging directory left behind")
	}
	if _, err := unpack(pack(t, "../escape"), out); err == nil {
		t.Fatal("path traversal accepted")
	}
}
