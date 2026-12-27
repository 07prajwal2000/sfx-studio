package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sinshu/go-meltysynth/meltysynth"
)

func put(t *testing.T, path, s string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// sine writes a stereo or mono test tone.
func sine(t *testing.T, path string, hz, sec, right float64) {
	t.Helper()
	a := &Audio{}
	a.grow(int(sec * SR))
	for i := range a.L {
		a.L[i] = 0.5 * math.Sin(2*math.Pi*hz*float64(i)/SR)
		a.R[i] = a.L[i] * right
	}
	if err := a.write(path, false); err != nil {
		t.Fatal(err)
	}
}

func buildFont(dir, body string) (*Font, *builtFont, error) {
	p := filepath.Join(dir, "font.json")
	os.WriteFile(p, []byte(body), 0o644)
	f, err := loadFont(p)
	if err != nil {
		return nil, nil, err
	}
	b, err := f.build()
	return f, b, err
}

func font(inst string) string {
	return `{"version":1,"kind":"font","name":"Test","soundfont":"src.sf2","instruments":[` + inst + `]}`
}

// play renders one track of a one-bar, four-second piece with a font.
func play(t *testing.T, b *builtFont, tr Track, pattern string) *Audio {
	t.Helper()
	sf, err := meltysynth.NewSoundFont(bytes.NewReader(b.data))
	if err != nil {
		t.Fatal(err)
	}
	tr.Volume, tr.Stem, tr.Gate, tr.Parts = 1, "s", 1, map[string]string{"a": pattern}
	m := &Music{Version: 1, Beats: 4, Tempo: 60, Key: "C major", Order: []string{"a"},
		Sections: map[string]Section{"a": {Bars: 1, Chords: "C", From: 1, To: 1}}, Tracks: map[string]Track{"x": tr}}
	if err := m.validate(); err != nil {
		t.Fatal(err)
	}
	a, err := m.renderTrack(sf, "x", 1, 4*SR)
	if err != nil {
		t.Fatal(err)
	}
	return &Audio{a.L[preroll:], a.R[preroll:]}
}

func level(x []float64, from, to float64) float64 {
	sum := 0.0
	x = x[int(from*SR):int(to*SR)]
	for _, v := range x {
		sum += v * v
	}
	return math.Sqrt(sum / float64(len(x)))
}

// checkSF2 checks the layout against the SoundFont 2.04 specification without using parseSF2.
func checkSF2(t *testing.T, b []byte) {
	t.Helper()
	le, got := binary.LittleEndian, map[string][]byte{}
	order := ""
	var walk func(b []byte)
	walk = func(b []byte) {
		for len(b) > 0 {
			id, n := string(b[:4]), int(le.Uint32(b[4:]))
			if n%2 != 0 || n > len(b)-8 {
				t.Fatalf("chunk %s has size %d, %d bytes left", id, n, len(b)-8)
			}
			if id == "RIFF" || id == "LIST" {
				order += string(b[8:12]) + " "
				walk(b[12 : 8+n])
			} else {
				order += id + " "
				got[id] = b[8 : 8+n]
			}
			b = b[8+n:]
		}
	}
	walk(b)
	for _, want := range []string{"sfbk INFO ifil isng INAM ", " sdta smpl pdta phdr pbag pmod pgen inst ibag imod igen shdr "} {
		if !strings.Contains(order, want) {
			t.Errorf("chunk order: %s", order)
		}
	}
	u := func(id string, size, i, at int) int { return int(le.Uint16(got[id][i*size+at:])) }
	last := func(id string, size int) int {
		if len(got[id])%size != 0 {
			t.Fatalf("%s is not made of %d-byte records", id, size)
		}
		return len(got[id])/size - 1
	}
	for _, x := range []struct {
		head      string
		size, at  int
		bag       string
		gen, mod  string
		end, refs int
	}{{"phdr", 38, 24, "pbag", "pgen", "pmod", 41, last("inst", 22)}, {"inst", 22, 20, "ibag", "igen", "imod", 53, last("shdr", 46)}} {
		heads, bags := last(x.head, x.size), last(x.bag, 4)
		if u(x.head, x.size, 0, x.at) != 0 || u(x.head, x.size, heads, x.at) != bags {
			t.Errorf("%s does not span %s", x.head, x.bag)
		}
		if u(x.bag, 4, bags, 0) != last(x.gen, 4) || u(x.bag, 4, bags, 2) != last(x.mod, 10) {
			t.Errorf("the last %s does not point at the terminal records", x.bag)
		}
		if !bytes.Equal(got[x.gen][last(x.gen, 4)*4:], make([]byte, 4)) || !bytes.Equal(got[x.mod][last(x.mod, 10)*10:], make([]byte, 10)) {
			t.Errorf("%s or %s has no terminal record", x.gen, x.mod)
		}
		for h := range heads {
			for z := u(x.head, x.size, h, x.at); z < u(x.head, x.size, h+1, x.at); z++ {
				g0, g1 := u(x.bag, 4, z, 0), u(x.bag, 4, z+1, 0)
				if g1 > g0 && u(x.gen, 4, g1-1, 0) == x.end {
					if u(x.gen, 4, g1-1, 2) >= x.refs {
						t.Errorf("%s %d points past the end", x.head, h)
					}
				} else if z != u(x.head, x.size, h, x.at) {
					t.Errorf("%s %d: zone without a target", x.head, h)
				}
			}
		}
	}
	at := 0
	for i := range last("shdr", 46) {
		r := got["shdr"][i*46:]
		f := func(o int) int { return int(le.Uint32(r[o:])) }
		if f(20) != at || f(24) <= at || f(28) < at || f(32) > f(24) || f(28) > f(32) {
			t.Fatalf("sample %d: bad positions", i)
		}
		at = f(24) + 46
		if at*2 > len(got["smpl"]) || !bytes.Equal(got["smpl"][f(24)*2:at*2], make([]byte, 92)) {
			t.Fatalf("sample %d is not followed by 46 zeros", i)
		}
		if kind := le.Uint16(r[44:]); kind == 2 || kind == 4 {
			if p := u("shdr", 46, int(le.Uint16(r[42:])), 42); p != i {
				t.Errorf("stereo sample %d: partner links to %d", i, p)
			}
		}
	}
	if at*2 != len(got["smpl"]) {
		t.Error("extra sample data")
	}
	if !bytes.HasPrefix(got["phdr"][last("phdr", 38)*38:], []byte("EOP\x00")) || !bytes.HasPrefix(got["inst"][last("inst", 22)*22:], []byte("EOI\x00")) || !bytes.HasPrefix(got["shdr"][last("shdr", 46)*46:], []byte("EOS\x00")) {
		t.Error("terminal header records are missing")
	}
}

func TestFontFromAudio(t *testing.T) {
	d := t.TempDir()
	sine(t, filepath.Join(d, "a.wav"), 440, 2, 1)
	sine(t, filepath.Join(d, "low.ogg"), 220, 2, 0.25)
	sine(t, filepath.Join(d, "boom.wav"), 200, 2.5, 1)
	r := preset(t, "hit")
	if err := r.save(filepath.Join(d, "hit.json")); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(d, "credits.json"), `{"a.wav":{"source":"https://example.org/a","license":"CC0"},"low.ogg":{"license":"CC-BY-NC 4.0"},"boom.wav":{"license":"unknown"}}`)
	body := font(`{"name":"Tone","file":"a.wav","root":"A4","loop":[0.5003,1.5011]},
		{"name":"Two","samples":[{"file":"a.wav","root":"A4"},{"file":"low.ogg","root":"A3","tune":1}]},
		{"name":"Plain Kit","kit":{"36":"boom.wav"}},
		{"name":"Monsters","program":9,"kit":{"36":"boom.wav","D2":{"file":"hit.json","gain":0.5}}}`)
	f, b, err := buildFont(d, body)
	if err != nil {
		t.Fatal(err)
	}
	checkSF2(t, b.data)
	if _, again, err := buildFont(d, body); err != nil || !bytes.Equal(b.data, again.data) || b.list != again.list {
		t.Errorf("a rebuild differs (%v)", err)
	}
	if want := []fontSlot{{"Tone", 0, 0}, {"Two", 0, 1}, {"Plain Kit", 128, 0}, {"Monsters", 128, 9}}; !reflect.DeepEqual(b.slots, want) {
		t.Errorf("slots %v", b.slots)
	}

	for note, hz := range map[string]float64{"A2": 110, "A4": 440, "D5": 587.33, "A5": 880} {
		x := play(t, b, Track{Instrument: "Tone"}, note).L
		count, first, end := 0, 0, 0 // held far beyond the 2 s recording
		worst, top := 0.0, 0.0
		for i := SR / 4; i < 15*SR/4; i++ {
			if x[i-1] < 0 && x[i] >= 0 {
				if count++; count == 1 {
					first = i
				}
				end = i
			}
			worst, top = math.Max(worst, math.Abs(x[i+1]-2*x[i]+x[i-1])), math.Max(top, math.Abs(x[i]))
		}
		if got := float64(count-1) * SR / float64(end-first); math.Abs(1200*math.Log2(got/hz)) > 3 {
			t.Errorf("%s sounds at %.2f Hz, want %.2f", note, got, hz)
		}
		// For a pure tone the second difference is at most (2 pi f / SR)^2 of its peak; a click is far above.
		if limit := math.Pow(2*math.Pi*hz/SR, 2) * top; worst > 1.3*limit+0.002*top {
			t.Errorf("%s: click in the loop, %v over %v", note, worst, limit)
		}
	}
	x := play(t, b, Track{Instrument: "two"}, "G#3") // below the midpoint: the stereo sample, tuned up to A3
	if q := level(x.R, 0.2, 0.8) / level(x.L, 0.2, 0.8); math.Abs(q-0.25) > 0.02 {
		t.Errorf("stereo balance is %v, want 0.25", q)
	}
	for _, tr := range []Track{{Drum: 36}, {Drum: 36, Kit: "monsters"}, {Drum: 36, Kit: "9"}, {Drum: 36, Kit: "128:9"}} {
		x := play(t, b, tr, "x . . . . . . .").L // the note ends after 0.5 s
		if a, z := level(x, 0.1, 0.3), level(x, 2.2, 2.45); z < 0.75*a || level(x, 2.6, 3) > 0.001*a {
			t.Errorf("kit %q does not play to its end: %v then %v", tr.Kit, a, z)
		}
	}
	sf, _ := meltysynth.NewSoundFont(bytes.NewReader(b.data))
	if _, err := findKit(sf, "Tone"); err == nil {
		t.Error("a melodic instrument was accepted as a kit")
	}

	warn := strings.Join(b.warn, "\n")
	for _, want := range []string{"boom.wav: licence unknown", "CC-BY-NC 4.0 does not allow commercial"} {
		if !strings.Contains(warn, want) || !strings.Contains(b.list, "WARNING: ") || !strings.Contains(b.list, want) || !strings.Contains(sf.Info.Comments, want) {
			t.Errorf("missing warning %q in %s", want, warn)
		}
	}
	if strings.Contains(warn, "a.wav") || strings.Contains(warn, "hit.json") || !strings.Contains(b.list, "https://example.org/a") || strings.Contains(b.list, d) {
		t.Errorf("licence list:\n%s\n%s", warn, b.list)
	}

	// Writing: never over something else.
	out := filepath.Join(d, "out.sf2")
	put(t, out, "my notes")
	if _, err := f.writeFont(b, out, true); err == nil {
		t.Error("overwrote a file that is not a SoundFont")
	}
	os.Remove(out)
	for range 2 {
		if _, err := f.writeFont(b, out, false); err != nil {
			t.Fatal(err)
		}
	}
	put(t, licensePath(out), "someone else's licence")
	if _, err := f.writeFont(b, out, true); err == nil {
		t.Error("overwrote a foreign licence file")
	}
	if left, _ := filepath.Glob(filepath.Join(d, "*.tmp")); len(left) > 0 {
		t.Error(left)
	}

	// The relative's side: copy from the shared font; its warnings travel along.
	put(t, filepath.Join(d, "src.sf2"), string(b.data))
	f2, c, err := buildFont(d, font(`"two",{"copy":"Monsters","program":3,"name":"Beasts"}`))
	if err != nil {
		t.Fatal(err)
	}
	checkSF2(t, c.data)
	if !strings.Contains(strings.Join(c.warn, "\n"), "boom.wav: licence unknown") {
		t.Errorf("warnings were lost in the copy: %v", c.warn)
	}
	if p, q := play(t, b, Track{Drum: 38, Kit: "9"}, "x"), play(t, c, Track{Drum: 38, Kit: "Beasts"}, "x"); !reflect.DeepEqual(p, q) {
		t.Error("the copied kit sounds different")
	}
	if _, err := f2.writeFont(c, filepath.Join(d, "src.sf2"), true); err == nil {
		t.Error("overwrote the font it copies from")
	}

	// Damaged files must give errors, not crashes.
	for n := 0; n < len(b.data); n += 1 + len(b.data)/300 {
		put(t, filepath.Join(d, "src.sf2"), string(b.data[:n]))
		if _, _, err := buildFont(d, font(`"Two"`)); err == nil {
			t.Fatalf("a font cut at %d bytes was accepted", n)
		}
	}
	bad := bytes.Clone(b.data)
	for i := bytes.LastIndex(bad, []byte("pdta")); i < len(bad); i++ {
		bad[i] ^= 0xFF
		if sf, err := parseSF2(bad); err == nil {
			build := &sfBuild{}
			for p := range sf.presets {
				build.copyPreset(sf, p)
			}
		}
		bad[i] ^= 0xFF
	}
}

func TestFontErrors(t *testing.T) {
	d := t.TempDir()
	sine(t, filepath.Join(d, "a.wav"), 440, 1, 1)
	put(t, filepath.Join(d, "src.sf2"), "RIFFjunk")
	put(t, filepath.Join(d, "quiet.wav"), "not audio")
	for _, x := range [][2]string{
		{`{"name":"A","file":"a.wav","pitch":3}`, "pitch"},
		{`{"name":"A","kit":{"36":{"fil":"a.wav"}}}`, "fil"},
		{`{"name":"A"}`, "exactly one"},
		{`{"file":"a.wav"}`, "name"},
		{`{"name":"A name that is too long","file":"a.wav"}`, "19"},
		{`{"name":"A","file":"a.wav","root":"H9"}`, "H9"},
		{`{"name":"A","file":"a.wav","gain":9}`, "gain"},
		{`{"name":"A","file":"a.wav","bank":128}`, "bank"},
		{`{"name":"A","file":"a.wav","program":128}`, "program"},
		{`{"name":"A","file":"a.wav","loop":[0.5]}`, "loop"},
		{`{"name":"A","file":"a.wav","loop":[0.5,3]}`, "lasts 1 s"},
		{`{"name":"A","file":"a.wav","low":"C5","high":"C4"}`, "no keys"},
		{`{"name":"A","samples":[{"file":"a.wav","high":"C5"},{"file":"a.wav","low":"C4"}]}`, "share keys"},
		{`{"name":"A","kit":{"36":"a.wav","C2":"a.wav"}}`, "same key"},
		{`{"name":"A","kit":{"36":{"file":"a.wav","loop":[0,1]}}}`, "loop"},
		{`{"name":"A","file":"a.wav","program":1},{"name":"B","file":"a.wav","program":1}`, "both use bank 0, program 1"},
		{`{"name":"A","file":"a.wav"},{"name":"a","file":"a.wav"}`, "called"},
		{`{"name":"A","file":"gone.wav"}`, "gone.wav"},
		{`{"name":"A","file":"quiet.wav"}`, "ffmpeg"},
		{`"Piano"`, "not a SoundFont"},
	} {
		if _, _, err := buildFont(d, font(x[0])); err == nil || !strings.Contains(err.Error(), x[1]) {
			t.Errorf("%s: got %v, want an error about %q", x[0], err, x[1])
		}
	}
}

// Copying every preset of the big font must keep every zone, generator, modulator and sample.
func TestFontCopyIsExact(t *testing.T) {
	f := &Font{Version: 1, Kind: "font", Name: "All", SoundFont: "GeneralUser-GS.sf2", dir: "."}
	src, err := f.source(f.SoundFont)
	if err != nil {
		t.Skip(err)
	}
	for _, p := range src.presets {
		s := fmt.Sprintf("%d:%d", p.bank, p.program)
		f.Instruments = append(f.Instruments, FontInst{Copy: s, Name: "p" + s})
	}
	b, err := f.build()
	if err != nil {
		t.Fatal(err)
	}
	checkSF2(t, b.data)
	copied, err := parseSF2(b.data)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range copied.presets {
		k, err := src.find(fmt.Sprintf("%d:%d", p.bank, p.program))
		if err != nil {
			t.Fatal(err)
		}
		if x, y := flatten(t, src, k), flatten(t, copied, i); !reflect.DeepEqual(x, y) {
			t.Errorf("%s changed", p.name)
		}
	}
	if !strings.Contains(b.list, "I cannot be 100% sure where all of the samples originated") || !strings.Contains(strings.Join(b.warn, "\n"), "not completely sure") {
		t.Error("the author's note about sample origins is missing")
	}
}

// flatten replaces indexes by what they point at, so presets of two files can be compared.
func flatten(t *testing.T, f *sfFile, i int) (out []any) {
	zones := func(kind, head string, size, at, i int) []sfZone {
		zs, err := f.zones(kind, f.rec[head], size, at, i)
		if err != nil {
			t.Fatal(err)
		}
		return zs
	}
	sample := func(i int) []any {
		r, u := f.rec["shdr"][i*46:], func(b []byte, o int) int { return int(binary.LittleEndian.Uint32(b[o:])) }
		s := u(r, 20)
		la, lb := u(r, 28)-s, u(r, 32)-s
		if lb > u(r, 24)-s { // one unlooped sample has a stray loop end, which the copy drops
			la, lb = 0, 0
		}
		return []any{string(r[:20]), la, lb, string(r[36:42]), string(r[44:46]), f.smpl[2*s : 2*u(r, 24)]}
	}
	for _, z := range zones("p", "phdr", 38, 24, i) {
		out = append(out, z.gens, z.mods)
		if z.ref < 0 {
			continue
		}
		out = append(out, string(f.rec["inst"][z.ref*22:z.ref*22+20]))
		for _, y := range zones("i", "inst", 22, 20, z.ref) {
			out = append(out, y.gens, y.mods)
			if y.ref >= 0 {
				out = append(out, sample(y.ref))
				if r := f.rec["shdr"][y.ref*46:]; r[44]&^1 != 0 {
					out = append(out, sample(int(binary.LittleEndian.Uint16(r[42:]))))
				}
			}
		}
	}
	return out
}
