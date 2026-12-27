package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/sinshu/go-meltysynth/meltysynth"
)

// ---- The recipe ----

// Font is a recipe with "kind": "font": the instruments of one custom SoundFont.
type Font struct {
	Version     int        `json:"version"`
	Kind        string     `json:"kind"`
	Name        string     `json:"name"`
	Author      string     `json:"author,omitempty"`
	SoundFont   string     `json:"soundfont,omitempty"` // where "copy" looks
	Instruments []FontInst `json:"instruments"`

	dir string
}

// FontInst is one of: copy, a single file, samples, or kit. A bare JSON string means copy.
type FontInst struct {
	Copy      string              `json:"copy,omitempty"`
	SoundFont string              `json:"soundfont,omitempty"`
	Name      string              `json:"name,omitempty"`
	Bank      *int                `json:"bank,omitempty"`
	Program   *int                `json:"program,omitempty"`
	Kit       map[string]KitSound `json:"kit,omitempty"` // key number or note -> sound
	Samples   []FontSound         `json:"samples,omitempty"`
	FontSound
}

type FontSound struct {
	File    string    `json:"file,omitempty"` // audio, or a sound recipe
	Root    string    `json:"root,omitempty"` // the key that plays it as recorded; default C4
	Low     string    `json:"low,omitempty"`
	High    string    `json:"high,omitempty"`
	Tune    float64   `json:"tune,omitempty"`
	Gain    float64   `json:"gain,omitempty"`
	Loop    []float64 `json:"loop,omitempty"` // start and end seconds; end 0 = end of file
	Release float64   `json:"release,omitempty"`
	Credit
}

type Credit struct {
	Source  string `json:"source,omitempty"`
	Author  string `json:"author,omitempty"`
	License string `json:"license,omitempty"`
}

// KitSound may be written as just a file name.
type KitSound struct{ FontSound }

func (i *FontInst) UnmarshalJSON(b []byte) error {
	if b[0] == '"' {
		return json.Unmarshal(b, &i.Copy)
	}
	type plain FontInst
	return strict(b, (*plain)(i))
}

func (k *KitSound) UnmarshalJSON(b []byte) error {
	if b[0] == '"' {
		return json.Unmarshal(b, &k.File)
	}
	return strict(b, &k.FontSound)
}

func (s *FontSound) fields() []field {
	return []field{
		{"tune", s.Tune, -48, 48, "semitones up or down; 0.01 is one cent"},
		{"gain", s.Gain, 0, 4, "level; 0 = default 1"},
		{"release", s.Release, 0, 20, "fade-out seconds after the note ends; 0 = default 0.3"},
	}
}

func keyNumber(s string) (int, error) {
	k, err := strconv.Atoi(s)
	if err != nil {
		if k, err = noteNumber(s); err != nil {
			return 0, fmt.Errorf("%q is not a key: use a note such as D2, or 0 to 127", s)
		}
	}
	if k < 0 || k > 127 {
		return 0, fmt.Errorf("key %q is outside 0 to 127", s)
	}
	return k, nil
}

func loadFont(path string) (*Font, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f := &Font{SoundFont: "GeneralUser-GS.sf2", dir: filepath.Dir(path)}
	if err = strict(b, f); err == nil {
		err = f.validate()
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

func (i *FontInst) isKit() bool { return i.Kit != nil }

func (f *Font) validate() error {
	var errs []error
	bad := func(f string, a ...any) { errs = append(errs, fmt.Errorf(f, a...)) }
	if f.Version != 1 {
		bad("version is %d, this tool reads version 1", f.Version)
	}
	if f.Kind != "font" {
		bad(`kind is %q, must be "font"`, f.Kind)
	}
	name := func(where, s string) {
		if s == "" || len(s) > 19 || strings.Trim(s, " ") != s || strings.ContainsFunc(s, func(r rune) bool { return r < 32 || r > 126 }) {
			bad("%s is %q, must be 1 to 19 plain ASCII characters", where, s)
		}
	}
	if f.Name == "" || len(f.Name) > 200 {
		bad("name must be 1 to 200 characters")
	}
	if len(f.Instruments) == 0 {
		bad("instruments is empty, a SoundFont needs at least one")
	}
	sound := func(where string, s FontSound) {
		for _, x := range s.fields() {
			if x.val < x.lo || x.val > x.hi {
				bad("%s.%s is %g, must be %g to %g", where, x.name, x.val, x.lo, x.hi)
			}
		}
		if s.File == "" {
			bad("%s needs a file", where)
		}
		if s.Loop != nil && (len(s.Loop) != 2 || s.Loop[0] < 0 || s.Loop[1] != 0 && s.Loop[1] <= s.Loop[0]) {
			bad("%s.loop must be [start, end] in seconds, end after start (end 0 = end of file)", where)
		}
	}
	for n := range f.Instruments {
		i := &f.Instruments[n]
		where := fmt.Sprintf("instruments[%d]", n)
		if s := cmp.Or(i.Name, i.Copy); s != "" {
			where += fmt.Sprintf(" (%s)", s)
		}
		kinds := 0
		for _, on := range []bool{i.Copy != "", i.File != "", i.Samples != nil, i.isKit()} {
			kinds += b2i(on)
		}
		if kinds != 1 {
			bad("%s needs exactly one of copy, file, samples or kit", where)
			continue
		}
		if i.Name != "" || i.Copy == "" {
			name(where+".name", i.Name)
		}
		top := 127
		if i.Copy != "" {
			top = 128
		}
		if i.Bank != nil && i.isKit() && *i.Bank != 128 {
			bad("%s.bank is %d, a kit is always in bank 128", where, *i.Bank)
		} else if i.Bank != nil && !i.isKit() && (*i.Bank < 0 || *i.Bank > top) {
			bad("%s.bank is %d, must be 0 to %d", where, *i.Bank, top)
		}
		if i.Program != nil && (*i.Program < 0 || *i.Program > 127) {
			bad("%s.program is %d, must be 0 to 127", where, *i.Program)
		}
		if i.SoundFont != "" && i.Copy == "" {
			bad("%s.soundfont only goes with copy", where)
		}
		if i.File != "" {
			sound(where, i.FontSound)
			continue
		}
		s := i.FontSound // what may be set beside copy, samples and kit
		s.Credit = Credit{}
		if i.Samples != nil {
			if s.Release < 0 || s.Release > 20 {
				bad("%s.release is %g, must be 0 to 20", where, s.Release)
			}
			s.Release = 0
		}
		if s.Root+s.Low+s.High != "" || s.Tune != 0 || s.Gain != 0 || s.Loop != nil || s.Release != 0 {
			bad("%s: root, low, high, tune, gain, loop and release belong to a single sample; set them inside samples or kit", where)
		}
		if i.Samples != nil && len(i.Samples) == 0 || i.isKit() && len(i.Kit) == 0 {
			bad("%s has no sounds", where)
		}
		for j, x := range i.Samples {
			sound(fmt.Sprintf("%s.samples[%d]", where, j), x)
		}
		for _, k := range keysOf(i.Kit) {
			x, w := i.Kit[k].FontSound, where+".kit."+k
			sound(w, x)
			if x.Root+x.Low+x.High != "" || x.Loop != nil || x.Release != 0 {
				bad("%s: kit sounds play once to their end, so root, low, high, loop and release do not apply", w)
			}
		}
	}
	return errors.Join(errs...)
}

// ---- The SoundFont 2 file format ----

type sfGen struct{ Op, Amount uint16 }

const ( // generator numbers used here
	genPan, genInstrument, genKeyRange, genRelease = 17, 41, 43, 38
	genCoarse, genFine, genSample, genModes        = 51, 52, 53, 54
	genRoot                                        = 58
)

type sfZone struct {
	gens []sfGen // without the instrument or sample
	mods [][5]uint16
	ref  int // instrument or sample, or -1 for a global zone
}

type sfPreset struct {
	name          string
	program, bank int
	more          [3]uint32 // library, genre, morphology
	zones         []sfZone
}

type sfInst struct {
	name  string
	zones []sfZone
}

type sfSample struct {
	name           string
	pcm            []byte // 16-bit little endian
	loopAt, loopTo int    // from its start
	rate           uint32
	pitch, fix     byte
	link, kind     uint16
}

// sfFile is a source font. Nothing in it is trusted: indexes are checked when they are followed.
type sfFile struct {
	path    string
	info    map[string]string
	has24   bool
	smpl    []byte
	rec     map[string][]byte // pdta chunks
	presets []sfPreset        // without zones
	insts   map[int]int       // already copied: number here -> number in the new font
	samples map[int]int
}

var recordSize = map[string]int{"phdr": 38, "pbag": 4, "pmod": 10, "pgen": 4, "inst": 22, "ibag": 4, "imod": 10, "igen": 4, "shdr": 46}

func chunks(b []byte, visit func(id string, data []byte) error) error {
	for len(b) > 0 {
		if len(b) < 8 {
			return errors.New("the file is damaged: stray bytes after a chunk")
		}
		id, n := string(b[:4]), uint64(binary.LittleEndian.Uint32(b[4:]))
		if n > uint64(len(b)-8) {
			return fmt.Errorf("the file is damaged or cut short: chunk %q is larger than what is left", id)
		}
		if err := visit(id, b[8:8+n]); err != nil {
			return err
		}
		b = b[min(uint64(len(b)), 8+n+n&1):]
	}
	return nil
}

func isSF2(b []byte) bool {
	return len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "sfbk"
}

func cstring(b []byte) string {
	b, _, _ = bytes.Cut(b, []byte{0})
	return string(b)
}

func parseSF2(b []byte) (*sfFile, error) {
	if !isSF2(b) {
		return nil, errors.New("not a SoundFont (.sf2) file")
	}
	if n := uint64(binary.LittleEndian.Uint32(b[4:])); n < 4 || n > uint64(len(b)-8) {
		return nil, errors.New("the file is damaged or cut short")
	} else {
		b = b[12 : 8+n]
	}
	f := &sfFile{info: map[string]string{}, rec: map[string][]byte{}, insts: map[int]int{}, samples: map[int]int{}}
	major := 0
	err := chunks(b, func(id string, list []byte) error {
		if id != "LIST" || len(list) < 4 {
			return nil
		}
		return chunks(list[4:], func(id string, d []byte) error {
			switch kind := string(list[:4]); {
			case kind == "INFO" && id == "ifil" && len(d) == 4:
				major = int(binary.LittleEndian.Uint16(d))
			case kind == "INFO":
				f.info[id] = strings.TrimSpace(cstring(d))
			case kind == "sdta" && id == "smpl":
				f.smpl = d
			case kind == "sdta" && id == "sm24":
				f.has24 = true
			case kind == "pdta" && recordSize[id] > 0:
				if len(d)%recordSize[id] != 0 || len(d) == 0 {
					return fmt.Errorf("the file is damaged: chunk %q has a wrong size", id)
				}
				f.rec[id] = d
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	if major != 2 {
		return nil, fmt.Errorf("this is SoundFont version %d, only version 2 (.sf2) can be copied from", major)
	}
	for _, id := range keysOf(recordSize) {
		if f.rec[id] == nil {
			return nil, fmt.Errorf("the file is damaged: chunk %q is missing", id)
		}
	}
	p := f.rec["phdr"]
	for i := range len(p)/38 - 1 {
		r := p[i*38:]
		x := sfPreset{name: cstring(r[:20]), program: int(binary.LittleEndian.Uint16(r[20:])), bank: int(binary.LittleEndian.Uint16(r[22:]))}
		for k := range x.more {
			x.more[k] = binary.LittleEndian.Uint32(r[26+4*k:])
		}
		f.presets = append(f.presets, x)
	}
	return f, nil
}

// zones reads the zones of header record i: kind is "p" (preset) or "i" (instrument).
func (f *sfFile) zones(kind string, header []byte, size, at, i int) ([]sfZone, error) {
	bag, gen, mod := f.rec[kind+"bag"], f.rec[kind+"gen"], f.rec[kind+"mod"]
	u16 := func(b []byte, o int) int { return int(binary.LittleEndian.Uint16(b[o:])) }
	from, to := u16(header, i*size+at), u16(header, (i+1)*size+at)
	if from >= to || to >= len(bag)/4 {
		return nil, errors.New("it has no valid zones")
	}
	end := uint16(genInstrument)
	if kind == "i" {
		end = genSample
	}
	var out []sfZone
	for z := from; z < to; z++ {
		g0, g1, m0, m1 := u16(bag, z*4), u16(bag, z*4+4), u16(bag, z*4+2), u16(bag, z*4+6)
		if g0 > g1 || g1 > len(gen)/4 || m0 > m1 || m1 > len(mod)/10 {
			return nil, errors.New("its zones are damaged")
		}
		zone := sfZone{ref: -1}
		for g := g0; g < g1; g++ {
			x := sfGen{uint16(u16(gen, g*4)), uint16(u16(gen, g*4+2))}
			if x.Op == end { // the specification ignores anything after it
				zone.ref = int(x.Amount)
				break
			}
			zone.gens = append(zone.gens, x)
		}
		for m := m0; m < m1; m++ {
			var x [5]uint16
			for k := range x {
				x[k] = uint16(u16(mod, m*10+2*k))
			}
			zone.mods = append(zone.mods, x)
		}
		if zone.ref < 0 && z > from {
			continue // also ignored by the specification: only the first zone can be global
		}
		out = append(out, zone)
	}
	if len(out) == 1 && out[0].ref < 0 {
		return nil, errors.New("it has no playable zones")
	}
	return out, nil
}

func (f *sfFile) find(name string) (int, error) {
	bank, prog, numeric := slot(name)
	for i, p := range f.presets { // same rules as findPreset
		if strings.EqualFold(p.name, name) || numeric && p.bank == bank && p.program == prog {
			return i, nil
		}
	}
	return 0, fmt.Errorf("no instrument %q in %s (list them: sfx instruments --soundfont %s)", name, filepath.Base(f.path), filepath.Base(f.path))
}

// sfBuild collects the new font.
type sfBuild struct {
	presets []sfPreset
	insts   []sfInst
	samples []sfSample
	made    map[string][]int // audio already added -> its samples
	warn    []string
}

func (b *sfBuild) copyPreset(f *sfFile, i int) (sfPreset, error) {
	p := f.presets[i]
	zs, err := f.zones("p", f.rec["phdr"], 38, 24, i)
	if err != nil {
		return p, err
	}
	for k := range zs {
		if zs[k].ref >= 0 {
			if zs[k].ref, err = b.copyInst(f, zs[k].ref); err != nil {
				return p, err
			}
		}
	}
	p.zones = zs
	return p, nil
}

func (b *sfBuild) copyInst(f *sfFile, i int) (int, error) {
	if n, ok := f.insts[i]; ok {
		return n, nil
	}
	rec := f.rec["inst"]
	if i >= len(rec)/22-1 {
		return 0, fmt.Errorf("it uses instrument %d, which does not exist", i)
	}
	x := sfInst{name: cstring(rec[i*22 : i*22+20])}
	zs, err := f.zones("i", rec, 22, 20, i)
	if err != nil {
		return 0, fmt.Errorf("instrument %q: %w", x.name, err)
	}
	global := map[uint16]int{}
	for k := range zs {
		g := maps.Clone(global)
		for _, x := range zs[k].gens {
			g[x.Op] = int(int16(x.Amount))
		}
		if zs[k].ref < 0 {
			global = g
			continue
		}
		if zs[k].ref, err = b.copySample(f, zs[k].ref); err != nil {
			return 0, fmt.Errorf("instrument %q: %w", x.name, err)
		}
		// A zone may shift its sample's start, end and loop. Players do not check those, so check here.
		s := b.samples[zs[k].ref]
		n := len(s.pcm) / 2
		start, end := g[0]+g[4]<<15, n+g[1]+g[12]<<15
		la, lb := s.loopAt+g[2]+g[45]<<15, s.loopTo+g[3]+g[50]<<15
		loops := g[genModes]&1 == 1
		if start < 0 || end > n+sfPad-1 || loops && (la < 0 || la >= lb || lb > n+sfPad-1 || start >= lb) {
			return 0, fmt.Errorf("instrument %q: a zone points outside sample %q", x.name, s.name)
		}
	}
	x.zones = zs
	b.insts = append(b.insts, x)
	f.insts[i] = len(b.insts) - 1
	return f.insts[i], nil
}

func (b *sfBuild) copySample(f *sfFile, i int) (int, error) {
	if n, ok := f.samples[i]; ok {
		return n, nil
	}
	if i >= len(f.rec["shdr"])/46-1 {
		return 0, fmt.Errorf("it uses sample %d, which does not exist", i)
	}
	r := f.rec["shdr"][i*46:]
	u := func(o int) int { return int(binary.LittleEndian.Uint32(r[o:])) }
	s := sfSample{name: cstring(r[:20]), rate: uint32(u(36)), pitch: r[40], fix: r[41],
		link: binary.LittleEndian.Uint16(r[42:]), kind: binary.LittleEndian.Uint16(r[44:])}
	start, end := u(20), u(24)
	switch {
	case s.kind&0x8000 != 0:
		return 0, fmt.Errorf("sample %q lives in the ROM of an old sound card, not in the file", s.name)
	case s.kind&0x10 != 0:
		return 0, fmt.Errorf("sample %q is compressed (.sf3), which is not supported", s.name)
	case start >= end || end > len(f.smpl)/2 || s.rate == 0 || s.rate > 1<<20:
		return 0, fmt.Errorf("sample %q is damaged", s.name)
	}
	s.pcm = f.smpl[2*start : 2*end]
	if la, lb := u(28)-start, u(32)-start; la >= 0 && la <= lb && lb <= end-start {
		s.loopAt, s.loopTo = la, lb // otherwise there is no usable loop, and copyInst rejects zones that need one
	}
	b.samples = append(b.samples, s)
	n := len(b.samples) - 1
	f.samples[i] = n // before following the link: partners point at each other
	link := 0
	if s.kind&^1 != 0 {
		var err error
		if link, err = b.copySample(f, int(s.link)); err != nil { // a dangling link: keep the sound, drop the link
			link, b.samples[n].kind = 0, 1
		}
	}
	b.samples[n].link = uint16(link)
	return n, nil
}

const sfPad = 46 // silent samples the specification wants after each sample

// addAudio stores a sound as one mono sample, or as a linked left and right pair.
func (b *sfBuild) addAudio(dir string, s FontSound) ([]int, error) {
	path := resolve(dir, s.File)
	id := fmt.Sprintf("%s|%v|%v", path, s.Gain, s.Loop)
	if at, ok := b.made[id]; ok {
		return at, nil
	}
	var a *Audio
	var err error
	if isRecipe(path) {
		var d Doc
		if d, err = loadDoc(path); err != nil {
			return nil, err
		}
		r, ok := d.(*Recipe)
		if !ok {
			return nil, fmt.Errorf("%s is music; use a sound recipe or an audio file", s.File)
		}
		a, err = r.render(1)
	} else {
		a, err = decode(path)
	}
	if err != nil {
		return nil, err
	}
	p := a.peak()
	if p == 0 {
		return nil, fmt.Errorf("%s is silent", s.File)
	}
	g := cmp.Or(s.Gain, 1)
	if p*g > 1 {
		if p*g > 1.02 { // decoded MP3s often overshoot a little
			b.warn = append(b.warn, fmt.Sprintf("%s: too loud at this gain, lowered to %.2f", filepath.Base(s.File), 1/p))
		}
		g = 1 / p
	}
	ch, kinds := [][]float64{a.L, a.R}, []uint16{4, 2} // left, right
	if slices.Equal(a.L, a.R) {
		ch, kinds = ch[:1], []uint16{1}
	} else {
		g *= math.Sqrt2 / 2 // players put a mono sample 3 dB down in both speakers; match it
	}
	la, lb := 0, 0
	if s.Loop != nil {
		var clean bool
		if ch, la, lb, clean, err = makeLoop(ch, s.Loop); err != nil {
			return nil, fmt.Errorf("%s: %w", s.File, err)
		}
		if !clean {
			b.warn = append(b.warn, fmt.Sprintf("%s: the loop may click; start it a little later so there is sound before it to blend with", filepath.Base(s.File)))
		}
	}
	name := strings.Map(func(r rune) rune {
		if r < 32 || r > 126 {
			return '_'
		}
		return r
	}, strings.TrimSuffix(filepath.Base(s.File), filepath.Ext(s.File)))
	var at []int
	for i, x := range ch {
		pcm := make([]byte, 0, 2*max(48, len(x)))
		for _, v := range x {
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(math.Round(max(-1, min(1, v*g))*32767))))
		}
		for len(pcm) < 2*48 { // shortest sample the specification allows
			pcm = append(pcm, 0)
		}
		if s.Loop == nil { // unused, but players complain about samples without a valid loop
			la, lb = 8, len(pcm)/2-8
		}
		n, link := name[:min(len(name), 19)], 0
		if len(ch) == 2 {
			n = name[:min(len(name), 17)] + []string{"_L", "_R"}[i]
			link = len(b.samples) + 1 - 2*i
		}
		at = append(at, len(b.samples))
		b.samples = append(b.samples, sfSample{n, pcm, la, lb, SR, 60, 0, uint16(link), kinds[i]})
	}
	b.made[id] = at
	return at, nil
}

func isRecipe(path string) bool { return strings.EqualFold(filepath.Ext(path), ".json") }

// makeLoop makes ch repeat smoothly between two times: it nudges the end to where the wave best
// matches the start, then blends the last moments into what comes just before the start.
func makeLoop(ch [][]float64, sec []float64) (_ [][]float64, s, e int, clean bool, err error) {
	n := len(ch[0])
	s, e = int(math.Round(sec[0]*SR)), int(math.Round(sec[1]*SR))
	if e == 0 {
		e = n
	}
	if e > n || e-s < 32 {
		return nil, 0, 0, false, fmt.Errorf("loop %g to %g does not fit: the sound lasts %g s", sec[0], sec[1], ms(n))
	}
	if w := min(SR/20, s, (e-s)/2); w >= 32 {
		match := func(e int) float64 {
			var ab, aa, bb float64
			for _, x := range ch {
				for i := 1; i <= w; i++ {
					p, q := x[e-i], x[s-i]
					ab, aa, bb = ab+p*q, aa+p*p, bb+q*q
				}
			}
			return ab / math.Sqrt(aa*bb+1e-20)
		}
		best, at := match(e), e
		for d := 1; d <= min(SR/80, (e-s)/4) && best < 0.999; d++ {
			for _, c := range []int{e + d, e - d} {
				if c <= n && c-w >= s {
					if m := match(c); m > best+0.005 {
						best, at = m, c
					}
				}
			}
		}
		e = at
		for k, x := range ch {
			x = slices.Clone(x[:e])
			for i := range w {
				t := (float64(i) + 0.5) / float64(w)
				even := math.Sqrt(t*t + (1-t)*(1-t) + 2*t*(1-t)*max(0, best)) // keep the loudness level
				x[e-w+i] = (x[e-w+i]*(1-t) + x[s-w+i]*t) / even
			}
			ch[k] = x
		}
	}
	clean = true
	for k, x := range ch {
		step := 0.0
		for i := s + 1; i < e; i++ {
			step = max(step, math.Abs(x[i]-x[i-1]))
		}
		clean = clean && math.Abs(x[s]-x[e-1]) <= 1.5*step
		// Players may read a little past the end, so continue as the loop does.
		ch[k] = append(slices.Clone(x[:e]), x[s:s+16]...)
	}
	if s < 8 { // the specification wants 8 samples before a loop; the same loop, 8 samples later
		s, e = s+8, e+8
	}
	return ch, s, e, clean, nil
}

type keyedSound struct {
	FontSound
	low, high, root int
	once            bool
}

func (b *sfBuild) addSounds(dir, name string, sounds []keyedSound) (int, error) {
	x := sfInst{name: name}
	for _, s := range sounds {
		at, err := b.addAudio(dir, s.FontSound)
		if err != nil {
			return 0, err
		}
		for i, sample := range at {
			z := sfZone{ref: sample}
			add := func(op uint16, v int) { z.gens = append(z.gens, sfGen{op, uint16(int16(v))}) }
			add(genKeyRange, s.low|s.high<<8) // must come first
			if len(at) == 2 {
				add(genPan, []int{-500, 500}[i])
			}
			release := 8000 // about 100 s, the longest allowed: the sound ends first
			if !s.once {
				release = int(math.Round(1200 * math.Log2(max(0.001, cmp.Or(s.Release, 0.3)))))
			}
			add(genRelease, release)
			if cents := int(math.Round(s.Tune * 100)); cents != 0 {
				add(genCoarse, cents/100)
				add(genFine, cents%100)
			}
			if s.Loop != nil {
				add(genModes, 1)
			}
			add(genRoot, s.root)
			x.zones = append(x.zones, z)
		}
	}
	b.insts = append(b.insts, x)
	return len(b.insts) - 1, nil
}

// spread gives every sample its keys: what is stated, else halfway to the neighbouring roots.
func spread(in []FontSound) ([]keyedSound, error) {
	var out []keyedSound
	for _, s := range in {
		k := keyedSound{FontSound: s, low: -1, high: -1, root: 60}
		for _, f := range []struct {
			s string
			v *int
		}{{s.Root, &k.root}, {s.Low, &k.low}, {s.High, &k.high}} {
			if f.s != "" {
				var err error
				if *f.v, err = keyNumber(f.s); err != nil {
					return nil, fmt.Errorf("%s: %w", s.File, err)
				}
			}
		}
		out = append(out, k)
	}
	pos := func(k keyedSound) int { // stated keys decide the order; a root may lie outside them
		if k.low >= 0 {
			return k.low
		}
		if k.high >= 0 {
			return min(k.root, k.high)
		}
		return k.root
	}
	slices.SortStableFunc(out, func(a, b keyedSound) int { return pos(a) - pos(b) })
	for i := range out {
		if i == 0 {
			out[i].low = max(0, out[i].low)
		}
		if i == len(out)-1 {
			if out[i].high < 0 {
				out[i].high = 127
			}
		} else if a, b := &out[i], &out[i+1]; a.high < 0 && b.low < 0 {
			a.high = (a.root + b.root) / 2
			b.low = a.high + 1
		} else if a.high < 0 {
			a.high = b.low - 1
		} else if b.low < 0 {
			b.low = a.high + 1
		}
	}
	for i, k := range out {
		if k.low > k.high {
			return nil, fmt.Errorf("%s has no keys left to play on (low %d, high %d); check root, low and high", k.File, k.low, k.high)
		}
		if i > 0 && k.low <= out[i-1].high {
			return nil, fmt.Errorf("%s and %s share keys %d to %d", out[i-1].File, k.File, k.low, min(k.high, out[i-1].high))
		}
	}
	return out, nil
}

// bytes writes the file. Every chunk has an even size and every list ends with its terminal record.
func (b *sfBuild) bytes(info [][2]string) ([]byte, error) {
	le := binary.LittleEndian
	chunk := func(id string, parts ...[]byte) []byte {
		d := bytes.Join(parts, nil)
		if len(d)%2 == 1 {
			d = append(d, 0)
		}
		return append(le.AppendUint32([]byte(id), uint32(len(d))), d...)
	}
	fixed := func(s string) []byte { return append([]byte(s), make([]byte, 20-len(s))...) }
	total := 0
	for _, s := range b.samples {
		total += len(s.pcm) + 2*sfPad
	}
	if total > 1<<30 {
		return nil, fmt.Errorf("the sounds add up to %d MB, the limit is 1024 MB", total>>20)
	}
	smpl := make([]byte, 0, total)
	var shdr []byte
	for _, s := range b.samples {
		at := uint32(len(smpl) / 2)
		smpl = append(append(smpl, s.pcm...), make([]byte, 2*sfPad)...)
		shdr = append(shdr, fixed(s.name)...)
		for _, v := range []uint32{at, at + uint32(len(s.pcm)/2), at + uint32(s.loopAt), at + uint32(s.loopTo), s.rate} {
			shdr = le.AppendUint32(shdr, v)
		}
		shdr = le.AppendUint16(le.AppendUint16(append(shdr, s.pitch, s.fix), s.link), s.kind)
	}
	shdr = append(shdr, append(fixed("EOS"), make([]byte, 26)...)...)

	most := len(b.samples)
	count := func(n int) uint16 { most = max(most, n); return uint16(n) }
	var bag, gen, mod []byte // of the list being written
	zones := func(zs []sfZone, op uint16) {
		for _, z := range zs {
			bag = le.AppendUint16(le.AppendUint16(bag, count(len(gen)/4)), count(len(mod)/10))
			gs := z.gens
			if z.ref >= 0 {
				gs = append(slices.Clone(gs), sfGen{op, uint16(z.ref)})
			}
			for _, g := range gs {
				gen = le.AppendUint16(le.AppendUint16(gen, g.Op), g.Amount)
			}
			for _, m := range z.mods {
				for _, v := range m {
					mod = le.AppendUint16(mod, v)
				}
			}
		}
	}
	finish := func() {
		bag = le.AppendUint16(le.AppendUint16(bag, count(len(gen)/4)), count(len(mod)/10))
		gen, mod = append(gen, make([]byte, 4)...), append(mod, make([]byte, 10)...)
	}
	var phdr, inst []byte
	head := func(name string, program, bank int, more [3]uint32) {
		phdr = append(phdr, fixed(name)...)
		for _, v := range []int{program, bank, int(count(len(bag) / 4))} {
			phdr = le.AppendUint16(phdr, uint16(v))
		}
		for _, v := range more {
			phdr = le.AppendUint32(phdr, v)
		}
	}
	for _, p := range b.presets {
		head(p.name, p.program, p.bank, p.more)
		zones(p.zones, genInstrument)
	}
	head("EOP", 0, 0, [3]uint32{})
	finish()
	pbag, pgen, pmod := bag, gen, mod
	bag, gen, mod = nil, nil, nil
	for _, x := range b.insts {
		inst = le.AppendUint16(append(inst, fixed(x.name)...), count(len(bag)/4))
		zones(x.zones, genSample)
	}
	inst = le.AppendUint16(append(inst, fixed("EOI")...), count(len(bag)/4))
	finish()
	if most > 65535 || max(len(b.samples), len(b.insts)) > 32767 {
		return nil, errors.New("too many instruments for one SoundFont; split it in two")
	}

	list := [][]byte{[]byte("INFO"), chunk("ifil", []byte{2, 0, 1, 0})}
	for _, kv := range info {
		if kv[1] != "" {
			list = append(list, chunk(kv[0], []byte(kv[1]), []byte{0}))
		}
	}
	body := chunk("RIFF", []byte("sfbk"), chunk("LIST", list...),
		chunk("LIST", []byte("sdta"), chunk("smpl", smpl)),
		chunk("LIST", []byte("pdta"), chunk("phdr", phdr), chunk("pbag", pbag), chunk("pmod", pmod), chunk("pgen", pgen),
			chunk("inst", inst), chunk("ibag", bag), chunk("imod", mod), chunk("igen", gen), chunk("shdr", shdr)))
	return body, nil
}

// ---- Licences ----

// credit is one line of the licence list.
type credit struct {
	title string
	used  []string
	Credit
	font *sfFile // for a copied SoundFont, with its licence file
	text string
}

type credits struct {
	list []*credit
	warn []string
}

func (c *credits) add(x credit, used string) {
	for _, o := range c.list {
		if o.title == x.title && o.Credit == x.Credit && o.font == x.font {
			if !slices.Contains(o.used, used) {
				o.used = append(o.used, used)
			}
			return
		}
	}
	x.used = []string{used}
	c.list = append(c.list, &x)
}

func (c Credit) or(d Credit) Credit {
	return Credit{cmp.Or(c.Source, d.Source), cmp.Or(c.Author, d.Author), cmp.Or(c.License, d.License)}
}

// sound records where a file came from: its own entry in font.json, then the credits.json beside
// it, then the entry of the whole instrument.
func (c *credits) sound(path string, own, whole Credit, used string) error {
	var noted Credit
	cp, base := filepath.Join(filepath.Dir(path), "credits.json"), filepath.Base(path)
	if b, err := os.ReadFile(cp); err == nil {
		all := map[string]map[string]string{}
		if err := json.Unmarshal(b, &all); err != nil {
			return fmt.Errorf("%s: %w", cp, err)
		}
		m := all[base]
		noted = Credit{m["source"], m["author"], m["license"]}
	} else if !os.IsNotExist(err) {
		return err
	}
	if strings.EqualFold(noted.License, "unknown") {
		noted.License = ""
	}
	if own.License != "" && noted.License != "" && !strings.EqualFold(own.License, noted.License) {
		c.warnf("%s: font.json says %s but credits.json says %s", base, own.License, noted.License)
	}
	c.add(credit{title: base, Credit: own.or(noted).or(whole)}, used)
	return nil
}

// from records a sound of the font, looking through a recipe to the recordings it uses.
func (c *credits) from(dir string, s FontSound, whole Credit, used string) error {
	path := resolve(dir, s.File)
	if !isRecipe(path) {
		return c.sound(path, s.Credit, whole, used)
	}
	r, err := loadRecipe(path)
	if err != nil {
		return err
	}
	synth := s.Credit
	synth.License = cmp.Or(synth.License, madeHere)
	c.add(credit{title: filepath.Base(path), Credit: synth}, used)
	for _, n := range r.layerNames() {
		if l := r.Layers[n]; l.Source == "sample" {
			if err := c.sound(r.path(l.File), Credit{}, s.Credit.or(whole), used+", in "+filepath.Base(path)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *credits) warnf(f string, a ...any) {
	if s := fmt.Sprintf(f, a...); !slices.Contains(c.warn, s) {
		c.warn = append(c.warn, s)
	}
}

const madeHere = "made with sfx-studio"

var (
	notWord   = regexp.MustCompile(`[^A-Z0-9]+`)
	limitedRE = regexp.MustCompile(`\b(NC|NON ?COMMERCIAL|PERSONAL|EDUCATIONAL)\b`)
	lockedRE  = regexp.MustCompile(`\b(ND|NO ?DERIV\w*|NO REDISTRIBUTION|NOT REDISTRIBUT\w*|ALL RIGHTS RESERVED|PROPRIETARY|ROYALTY FREE)\b`)
	freeRE    = regexp.MustCompile(`^(CC ?0|CC ZERO)( 1 0)?( UNIVERSAL)?$|^PUBLIC DOMAIN$|^(MY )?OWN (WORK|RECORDING)$|^MADE WITH SFX STUDIO$`)
	byRE      = regexp.MustCompile(`^(CC|CREATIVE COMMONS|OGA) (BY|ATTRIBUTION)( SA| SHARE ?ALIKE)?( \d \d)?( INTERNATIONAL| UNPORTED)?$`)
)

// judge warns about anything it cannot positively recognise as shareable.
func (c *credits) judge(x *credit) {
	name, words := x.title, strings.TrimSpace(notWord.ReplaceAllString(strings.ToUpper(x.License), " "))
	switch {
	case words == "" || words == "UNKNOWN":
		if x.font != nil && (x.text != "" || x.font.info["ICMT"] != "") {
			c.warnf("%s: this tool cannot judge its licence; read the text in the licence list before sharing", name)
		} else {
			c.warnf("%s: licence unknown; do not share this SoundFont until you have found it", name)
		}
	case limitedRE.MatchString(words):
		c.warnf("%s: %s does not allow commercial use, such as in a game you sell", name, x.License)
	case lockedRE.MatchString(words):
		c.warnf("%s: %s may forbid sharing it, or changing it, as part of a SoundFont", name, x.License)
	case freeRE.MatchString(words):
	case byRE.MatchString(words):
		if x.Author == "" {
			c.warnf("%s: %s requires naming the author, who is not recorded", name, x.License)
		}
	default:
		c.warnf("%s: licence %q is not one this tool knows; check that it allows sharing", name, x.License)
	}
	if x.font == nil {
		return
	}
	text := x.text + "\n" + x.font.info["ICMT"]
	if strings.Contains(oneLine(text), "cannot be 100% sure where all of the samples originated") {
		c.warnf("%s: its author is not completely sure where all of its samples came from (see the licence text)", name)
	}
	for _, l := range strings.Split(text, "\n") { // a font made by this tool passes its warnings on
		if w, ok := strings.CutPrefix(strings.TrimSpace(l), "WARNING: "); ok {
			c.warnf("%s", w)
		}
	}
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

const listMark = "Sounds and licences in the SoundFont "

func (c *credits) report(name string) string {
	for _, x := range c.list {
		c.judge(x)
	}
	var s strings.Builder
	fmt.Fprintf(&s, "%s%q\nBuilt with sfx-studio. Keep this list with the .sf2 file when you share it.\n\n", listMark, name)
	for _, w := range c.warn {
		fmt.Fprintf(&s, "WARNING: %s\n", w)
	}
	if len(c.warn) > 0 {
		s.WriteString("\n")
	}
	for _, x := range c.list {
		s.WriteString(x.title + "\n")
		row := func(k, v string) {
			if v != "" {
				fmt.Fprintf(&s, "  %-10s %s\n", k+":", oneLine(v))
			}
		}
		row("used in", strings.Join(x.used, "; "))
		row("source", x.Source)
		if x.font != nil {
			row("font name", x.font.info["INAM"])
			row("author", cmp.Or(x.Author, x.font.info["IENG"]))
			row("copyright", x.font.info["ICOP"])
			row("licence", cmp.Or(x.License, "see its text below"))
		} else {
			row("author", x.Author)
			row("licence", cmp.Or(x.License, "UNKNOWN"))
		}
	}
	for _, x := range c.list {
		if x.font == nil {
			continue
		}
		if x.text != "" {
			fmt.Fprintf(&s, "\n==== Licence file of %s ====\n\n%s\n", x.title, x.text)
		}
		note := x.font.info["ICMT"]
		_, body, _ := strings.Cut(note, "\n\n") // after its title
		if note != "" && (body == "" || !strings.Contains(oneLine(x.text), oneLine(body))) {
			fmt.Fprintf(&s, "\n==== Comment inside %s ====\n\n%s\n", x.title, note)
		}
	}
	return s.String()
}

// ---- Building ----

func licensePath(font string) string {
	return strings.TrimSuffix(font, filepath.Ext(font)) + "-LICENSE.txt"
}

func (f *Font) source(name string) (*sfFile, error) {
	p, err := (&Music{SoundFont: name, dir: f.dir}).fontPath()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	sf, err := parseSF2(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	sf.path = p
	return sf, nil
}

type fontSlot struct {
	Name    string `json:"name"`
	Bank    int    `json:"bank"`
	Program int    `json:"program"`
}

type builtFont struct {
	data  []byte
	list  string // licences
	warn  []string
	slots []fontSlot
}

func (f *Font) build() (*builtFont, error) {
	b := &sfBuild{made: map[string][]int{}}
	c := &credits{}
	sources := map[string]*sfFile{} // by path
	free := make([]bool, len(f.Instruments))
	for n := range f.Instruments {
		i := &f.Instruments[n]
		p, err := f.instrument(b, c, sources, i)
		if err != nil {
			return nil, fmt.Errorf("instruments[%d] (%s): %w", n, cmp.Or(i.Name, i.Copy), err)
		}
		p.name = cmp.Or(i.Name, p.name)
		if i.Bank != nil {
			p.bank = *i.Bank
		}
		if i.Program != nil {
			p.program = *i.Program
		}
		free[n] = i.Program == nil && i.Copy == ""
		b.presets = append(b.presets, p)
	}
	taken, names := map[[2]int]string{}, map[string]bool{}
	for n, p := range b.presets {
		if names[strings.ToLower(p.name)] {
			return nil, fmt.Errorf("two instruments are called %q; give one another name", p.name)
		}
		names[strings.ToLower(p.name)] = true
		if at := [2]int{p.bank, p.program}; !free[n] {
			if o, dup := taken[at]; dup {
				return nil, fmt.Errorf("%q and %q both use bank %d, program %d; set another program for one", o, p.name, p.bank, p.program)
			}
			taken[at] = p.name
		}
	}
	for n := range b.presets { // the rest take the first free programs
		p := &b.presets[n]
		for free[n] {
			if p.program > 127 {
				return nil, fmt.Errorf("bank %d is full", p.bank)
			}
			if _, used := taken[[2]int{p.bank, p.program}]; !used {
				taken[[2]int{p.bank, p.program}] = p.name
				break
			}
			p.program++
		}
	}
	slices.SortFunc(b.presets, func(x, y sfPreset) int { return cmp.Or(x.bank-y.bank, x.program-y.program) })

	list := c.report(f.Name)
	var rights []string
	for _, x := range c.list {
		if x.font != nil && x.font.info["ICOP"] != "" {
			rights = append(rights, x.title+": "+x.font.info["ICOP"])
		}
	}
	fit := func(s string, n int) string { // INFO text is ASCII, with a size limit
		s = strings.Map(func(r rune) rune {
			if r > 126 || r < 32 && r != '\n' {
				return '?'
			}
			return r
		}, strings.ReplaceAll(s, "\r", ""))
		if more := " (cut short)"; len(s) > n {
			s = s[:n-len(more)] + more
		}
		return s
	}
	data, err := b.bytes([][2]string{{"isng", "EMU8000"}, {"INAM", fit(f.Name, 255)}, {"IENG", fit(f.Author, 255)},
		{"ICOP", fit(strings.Join(rights, "; "), 255)}, {"ICMT", fit(list, 65535)}, {"ISFT", "sfx-studio"}})
	if err != nil {
		return nil, err
	}
	if _, err := meltysynth.NewSoundFont(bytes.NewReader(data)); err != nil { // never hand over a font we cannot play
		return nil, fmt.Errorf("the finished SoundFont does not load: %w", err)
	}
	out := &builtFont{data: data, list: list, warn: append(c.warn, b.warn...)}
	for _, p := range b.presets {
		out.slots = append(out.slots, fontSlot{p.name, p.bank, p.program})
	}
	return out, nil
}

func (f *Font) instrument(b *sfBuild, c *credits, sources map[string]*sfFile, i *FontInst) (sfPreset, error) {
	if i.Copy != "" {
		name := cmp.Or(i.SoundFont, f.SoundFont)
		if sources[name] == nil {
			src, err := f.source(name)
			if err != nil {
				return sfPreset{}, err
			}
			for _, o := range sources { // the same file by another path
				if o.path == src.path {
					src = o
				}
			}
			sources[name] = src
			if src.has24 {
				// ponytail: 16-bit only, which is also all this tool plays; copy sm24 if another player needs it
				b.warn = append(b.warn, filepath.Base(src.path)+": 24-bit samples are copied as 16-bit")
			}
		}
		src := sources[name]
		at, err := src.find(i.Copy)
		if err != nil {
			return sfPreset{}, err
		}
		p, err := b.copyPreset(src, at)
		if err != nil {
			return p, fmt.Errorf("cannot be copied from %s: %w", filepath.Base(src.path), err)
		}
		text, err := os.ReadFile(licensePath(src.path))
		if err != nil && !os.IsNotExist(err) {
			return p, err
		}
		c.add(credit{title: filepath.Base(src.path), Credit: i.Credit, font: src,
			text: strings.TrimSpace(strings.ReplaceAll(string(text), "\r", ""))}, cmp.Or(i.Name, p.name))
		return p, nil
	}
	p := sfPreset{name: i.Name}
	var sounds []keyedSound
	var err error
	whole := i.Credit
	switch {
	case i.isKit():
		p.bank = 128
		keys := map[int]string{}
		for _, k := range keysOf(i.Kit) {
			n, err := keyNumber(k)
			if err != nil {
				return p, err
			}
			if n == 0 {
				return p, errors.New("key 0 cannot be used in a kit: music recipes read drum 0 as no drum")
			}
			if o, dup := keys[n]; dup {
				return p, fmt.Errorf("kit keys %q and %q are the same key", o, k)
			}
			keys[n] = k
			sounds = append(sounds, keyedSound{i.Kit[k].FontSound, n, n, n, true})
		}
		slices.SortFunc(sounds, func(a, b keyedSound) int { return a.root - b.root })
	case i.File != "":
		sounds, err = spread([]FontSound{i.FontSound})
		whole = Credit{}
	default:
		for j := range i.Samples {
			i.Samples[j].Release = cmp.Or(i.Samples[j].Release, i.Release)
		}
		sounds, err = spread(i.Samples)
	}
	if err != nil {
		return p, err
	}
	for _, s := range sounds {
		if err := c.from(f.dir, s.FontSound, whole, i.Name); err != nil {
			return p, err
		}
	}
	at, err := b.addSounds(f.dir, i.Name, sounds)
	p.zones = []sfZone{{ref: at}}
	return p, err
}

// writeFont saves the font and its licence list, and refuses to replace anything else.
func (f *Font) writeFont(b *builtFont, out string, force bool) (sum string, err error) {
	if !strings.EqualFold(filepath.Ext(out), ".sf2") {
		return "", fmt.Errorf("%s: the output must end in .sf2", out)
	}
	if st, err := os.Stat(out); err == nil {
		old := []byte(nil)
		if !st.IsDir() {
			if old, err = os.ReadFile(out); err != nil {
				return "", err
			}
		}
		if !isSF2(old) {
			return "", fmt.Errorf("%s exists and is not a SoundFont; pick another name", out)
		}
		for _, i := range f.Instruments {
			if i.Copy != "" {
				p, err := (&Music{SoundFont: cmp.Or(i.SoundFont, f.SoundFont), dir: f.dir}).fontPath()
				if err != nil {
					return "", err
				}
				if s, err := os.Stat(p); err == nil && os.SameFile(s, st) {
					return "", fmt.Errorf("%s is a font this recipe copies from; pick another name", out)
				}
			}
		}
		if sf, err := parseSF2(old); (err != nil || sf.info["ISFT"] != "sfx-studio") && !force {
			return "", fmt.Errorf("%s was not made by this tool; pick another name or add --force-overwrite", out)
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}
	list := licensePath(out)
	if old, err := os.ReadFile(list); err == nil && !strings.HasPrefix(string(old), listMark) || err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("%s exists and was not written by this tool; pick another name for the SoundFont", list)
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return "", err
	}
	if err := replaceFile(list, []byte(b.list)); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(b.data)), replaceFile(out, b.data)
}

// replaceFile leaves either the old file or the complete new one.
func replaceFile(path string, b []byte) error {
	t, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(t.Name()) // does nothing once renamed
	_, err = t.Write(b)
	if err = errors.Join(err, t.Close()); err != nil {
		return err
	}
	return os.Rename(t.Name(), path)
}
