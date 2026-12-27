package main

import (
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func preset(t *testing.T, name string) *Recipe {
	t.Helper()
	b, err := presetFS.ReadFile("presets/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := parseRecipe(b, ".")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func take(t *testing.T, r *Recipe, n int) *Audio {
	t.Helper()
	a, err := r.render(n)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestPresets(t *testing.T) {
	for _, name := range actions() {
		if name == "battle" {
			continue // music, see music_test.go
		}
		r := preset(t, name)
		for _, m := range materialNames() { // every material and extreme must hold up
			for _, x := range []float64{0, 1} {
				r.Material, r.Weight, r.Force = m, x, 1-x
				if p := take(t, r, 2).peak(); math.IsNaN(p) || p > 0.9999 {
					t.Errorf("%s/%s: peak %v", name, m, p)
				}
			}
		}
		r = preset(t, name)
		a, b := take(t, r, 1), take(t, r, 1)
		if !slices.Equal(a.L, b.L) || !slices.Equal(a.R, b.R) {
			t.Errorf("%s is not reproducible", name)
		}
		if slices.Equal(a.L, take(t, r, 2).L) {
			t.Errorf("%s takes are identical", name)
		}
		if end := math.Abs(a.L[len(a.L)-1]); end > 1e-6 {
			t.Errorf("%s ends with a click: %v", name, end)
		}
		if rep, _ := analyse(a); math.Abs(rep.PeakAt-r.Impact) > 0.06 {
			t.Errorf("%s peaks at %v, impact is %v", name, rep.PeakAt, r.Impact)
		}
	}
}

func TestEdit(t *testing.T) {
	r := preset(t, "hit")
	n, err := r.edit([]string{"layers.thump.decay=0.3", "material=stone", "layers.rip=null", "layers.zap.source=tone", "layers.zap.freq=300"})
	if err != nil {
		t.Fatal(err)
	}
	if n.Layers["thump"].Decay != 0.3 || n.Material != "stone" || n.Layers["zap"].Gain != 1 || len(n.Layers) != len(r.Layers) {
		t.Errorf("bad edit: %+v", n)
	}
	for _, bad := range []string{"layers.thump.dekay=1", "weight=3", "material=cheese", "layers.swish.at=-9", "nonsense", "layers.nope=null"} {
		if _, err := r.edit([]string{bad}); err == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
}

func TestSaveAsKeepsLinks(t *testing.T) {
	d := t.TempDir()
	r := preset(t, "hit")
	r.dir = d
	r.Layers["bite"] = Layer{Source: "sample", File: "samples/bite.wav", Gain: 1, Decay: 0.1}
	if err := r.save(filepath.Join(d, "sub", "x.json")); err != nil {
		t.Fatal(err)
	}
	if f := r.Layers["bite"].File; f != "../samples/bite.wav" {
		t.Error(f)
	}
}

func TestTuning(t *testing.T) {
	if f := snap(450, "D minor"); math.Abs(f-440) > 0.01 {
		t.Error(f)
	}
	r, err := parseRecipe([]byte(`{"version":1,"material":"wood","layers":{"p":{"source":"pluck","freq":440,"tuned":true,"decay":2}}}`), ".")
	if err != nil {
		t.Fatal(err)
	}
	x := take(t, r, 1).L
	buf := make([]complex128, 32768)
	for i := range buf {
		buf[i] = complex(x[2000+i], 0)
	}
	fft(buf)
	best, at := 0.0, 0
	for k := 200; k < 400; k++ { // 293 to 586 Hz
		if e := real(buf[k])*real(buf[k]) + imag(buf[k])*imag(buf[k]); e > best {
			best, at = e, k
		}
	}
	if f := float64(at) * SR / 32768; math.Abs(f-440) > 2 {
		t.Errorf("pluck at 440 Hz sounds at %v", f)
	}
	if _, _, err := parseKey("H minor"); err == nil || !strings.Contains(err.Error(), "key") {
		t.Error("bad key accepted")
	}
}
