package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFontClip(t *testing.T) {
	dir := t.TempDir()
	tone := make([]float64, SR/4)
	for i := range tone {
		tone[i] = float64(i%100)/100 - .5
	}
	long := append(append([]float64{}, tone...), tone...)
	for n, x := range map[string][]float64{"a.wav": tone, "b.wav": long} {
		if err := (&Audio{L: x, R: x}).write(filepath.Join(dir, n), false); err != nil {
			t.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(dir, "f.json"), []byte(`{"version":1,"kind":"font","name":"T","instruments":[{"name":"Kit","kit":{"36":"a.wav","37":"b.wav"}}]}`), 0o644)
	f, err := loadFont(filepath.Join(dir, "f.json"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.build()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "f.sf2"), b.data, 0o644); err != nil {
		t.Fatal(err)
	}
	get := func(ref string, take int) int {
		a, err := fontClip(dir, "f.sf2", ref, take)
		if err != nil {
			t.Fatal(ref, err)
		}
		return len(a.L)
	}
	one, two := get("Kit:36-37", 1), get("Kit:36-37", 2)
	if two < one*3/2 {
		t.Errorf("take 2 should play the longer sound on key 37: %d, %d", one, two)
	}
	if get("Kit:36-37", 3) != one {
		t.Error("take 3 should wrap round to key 36")
	}
	a, _ := fontClip(dir, "f.sf2", "Kit:36", 1)
	for i, x := range tone {
		if math.Abs(a.L[i]-x) > 1e-4 {
			t.Fatalf("a kit sound must play exactly as stored; sample %d is %g, not %g", i, a.L[i], x)
		}
	}
	doc := filepath.Join(dir, "f-README.md")
	if err := writeFontDoc(filepath.Join(dir, "f.sf2"), doc, f.labels()); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(doc); !strings.Contains(string(b), "| 37 | b | 0.50 |") {
		t.Errorf("the guide does not list key 37:\n%s", b)
	}
	os.WriteFile(doc, []byte("mine"), 0o644)
	if writeFontDoc(filepath.Join(dir, "f.sf2"), doc, nil) == nil {
		t.Error("the guide must not replace a file it did not write")
	}
	for _, bad := range []string{"Kit", "Kit:x", "Kit:40-36", "Kit:128", "Kit:90", "Nope:36"} {
		if _, err := fontClip(dir, "f.sf2", bad, 1); err == nil {
			t.Errorf("%s: expected an error", bad)
		}
	}
}
