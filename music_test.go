package main

import (
	"math"
	"strings"
	"testing"
)

func battle(t *testing.T) *Music {
	t.Helper()
	b, err := presetFS.ReadFile("presets/battle.json")
	if err != nil {
		t.Fatal(err)
	}
	m, err := parseMusic(b, ".")
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestPatterns(t *testing.T) {
	m := battle(t)
	m.Humanize, m.Order = 0, []string{"a"}
	m.Sections = map[string]Section{"a": {Bars: 2, Chords: "Dm A7", From: 1, To: 1}}
	m.Tracks = map[string]Track{"x": {Instrument: "0", Low: "D3", Volume: 1, Stem: "s", Gate: 1, Parts: map[string]string{"a": "1 3 5 8^ | c - . D4"}}}
	ns, err := m.notes("x", 1)
	if err != nil {
		t.Fatal(err)
	}
	var got []int
	for _, n := range ns {
		got = append(got, n.key)
	}
	want := []int{50, 53, 57, 74, 57, 61, 52, 55, 62} // D F A D | A7 in the octave above D3 | D4
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if d := ns[4].end - ns[4].start; math.Abs(d-0.8) > 0.01 {
		t.Errorf("held chord lasts %v s, want 0.8", d)
	}
	m.Tracks["x"].Parts["a"] = "1 huh"
	if err := m.validate(); err == nil || !strings.Contains(err.Error(), "huh") {
		t.Errorf("bad step not reported: %v", err)
	}
}

// One pass of the loop must equal the second of two passes: tails and echoes wrap exactly.
func TestLoopIsSeamless(t *testing.T) {
	m := battle(t)
	if _, err := m.fontPath(); err != nil {
		t.Skip(err)
	}
	m.Humanize, m.Tempo, m.Order = 0, 120, []string{"a"}
	m.Sections = map[string]Section{"a": {Bars: 2, Chords: "Dm A7", From: 1, To: 1}}
	p := map[string]string{"a": "1 3 5 8 | c - - -"}
	m.Tracks = map[string]Track{
		"a": {Instrument: "Pipe Organ", Volume: 1, Stem: "s", Send: 1, Parts: p},
		"b": {Drum: 49, Volume: 1, Stem: "s", Send: 1, Parts: map[string]string{"a": "x . . x"}}}
	one, err := m.renderStems(1)
	if err != nil {
		t.Fatal(err)
	}
	m.Order = []string{"a", "a"}
	two, err := m.renderStems(1)
	if err != nil {
		t.Fatal(err)
	}
	x, y := one["s"].L, two["s"].L
	if len(y) != 2*len(x) || len(x) != 4*SR {
		t.Fatalf("lengths %d and %d", len(x), len(y))
	}
	worst := 0.0
	for i := range x {
		worst = math.Max(worst, math.Abs(x[i]-y[len(x)+i]))
	}
	if worst > 0.003*one["s"].peak() {
		t.Errorf("loop differs from continuous playback by %v (peak %v)", worst, one["s"].peak())
	}
}
