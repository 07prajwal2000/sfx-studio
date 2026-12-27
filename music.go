package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/sinshu/go-meltysynth/meltysynth"
)

// Music is a recipe with "kind": "music".
type Music struct {
	Version   int                `json:"version"`
	Kind      string             `json:"kind"`
	Action    string             `json:"action,omitempty"`
	Tempo     float64            `json:"tempo"`
	Beats     int                `json:"beats"`
	Key       string             `json:"key"`
	Loop      bool               `json:"loop"`
	Seed      int64              `json:"seed"`
	Humanize  float64            `json:"humanize"`
	Room      float64            `json:"room"`
	Glue      float64            `json:"glue"`
	PeakDB    float64            `json:"peak_db"`
	SoundFont string             `json:"soundfont"`
	SHA       string             `json:"soundfont_sha256"`
	Style     string             `json:"style,omitempty"`
	Order     []string           `json:"order"`
	Sections  map[string]Section `json:"sections"`
	Tracks    map[string]Track   `json:"tracks"`

	dir   string
	style Style
}

type Section struct {
	Bars   int     `json:"bars"`
	Chords string  `json:"chords"` // one per bar, repeating
	From   float64 `json:"from"`   // intensity at its start and end
	To     float64 `json:"to"`
}

type Track struct {
	Instrument string            `json:"instrument,omitempty"` // SoundFont name or program number
	Drum       int               `json:"drum,omitempty"`       // or a drum-kit key
	Kit        string            `json:"kit,omitempty"`        // which drum kit (bank 128); default is program 0
	Sound      string            `json:"sound,omitempty"`      // or an SFX recipe
	Low        string            `json:"low,omitempty"`        // chord roots sit in the octave above this note
	Gate       float64           `json:"gate,omitempty"`
	Volume     float64           `json:"volume"`
	Pan        float64           `json:"pan,omitempty"`
	Send       float64           `json:"send,omitempty"`
	LowCut     float64           `json:"lowcut,omitempty"`
	HighCut    float64           `json:"highcut,omitempty"`
	Stem       string            `json:"stem"`
	Parts      map[string]string `json:"parts"` // section -> pattern
}

type note struct {
	start, end float64 // seconds
	key        int
	vel        float64 // 0 to 1
}

func keysOf[T any](m map[string]T) []string {
	var n []string
	for k := range m {
		n = append(n, k)
	}
	slices.Sort(n)
	return n
}

func (m *Music) fields() []field {
	return []field{
		{"tempo", m.Tempo, 30, 300, "beats per minute"},
		{"beats", float64(m.Beats), 2, 12, "beats per bar"},
		{"humanize", m.Humanize, 0, 1, "small random timing and loudness differences"},
		{"room", m.Room, 0, 2, "amount of shared room echo"},
		{"glue", m.Glue, 0, 6, "soft saturation: louder and denser"},
		{"peak_db", m.PeakDB, -40, 0, "loudest sample, in dBFS"},
	}
}

func (t *Track) fields() []field {
	return []field{
		{"volume", t.Volume, 0, 4, "level; every track is loudness-matched first"},
		{"pan", t.Pan, -1, 1, "-1 left, 1 right"},
		{"send", t.Send, 0, 2, "how much goes to the shared room"},
		{"gate", t.Gate, 0, 1, "note length: 0.4 short, 1 connected; 0 = default 0.95"},
		{"drum", float64(t.Drum), 0, 127, "drum-kit key: 36 kick, 38 snare, 49 crash"},
		{"lowcut", t.LowCut, 0, 20000, "remove below this Hz"},
		{"highcut", t.HighCut, 0, 20000, "remove above this Hz"},
	}
}

func parseMusic(b []byte, dir string) (*Music, error) {
	m := &Music{Beats: 4, Loop: true, PeakDB: -1, dir: dir, style: defaultStyle}
	if err := strict(b, m); err != nil {
		return nil, err
	}
	var err error
	if m.style, err = loadStyle(dir, m.Style); err != nil {
		return nil, err
	}
	if m.Key == "" {
		m.Key = m.style.Key
	}
	return m, m.validate()
}

func (m *Music) validate() error {
	var errs []error
	bad := func(f string, a ...any) { errs = append(errs, fmt.Errorf(f, a...)) }
	ranges := func(prefix string, fs []field) {
		for _, f := range fs {
			if f.val < f.lo || f.val > f.hi {
				bad("%s%s is %g, must be %g to %g", prefix, f.name, f.val, f.lo, f.hi)
			}
		}
	}
	if m.Version != 1 {
		bad("version is %d, this tool reads version 1", m.Version)
	}
	if _, _, err := parseKey(m.Key); err != nil {
		bad("%w", err)
	}
	ranges("", m.fields())
	if len(m.Order) == 0 || len(m.Tracks) == 0 {
		bad("music needs at least one track, and an order of sections")
	}
	bars := 0
	for _, s := range m.Order {
		if _, ok := m.Sections[s]; !ok {
			bad("order names section %q, which does not exist", s)
		}
		bars += m.Sections[s].Bars
	}
	if bars > 1000 {
		bad("%d bars is too long, the limit is 1000", bars)
	}
	for _, n := range keysOf(m.Sections) {
		s := m.Sections[n]
		if s.Bars < 1 {
			bad("sections.%s.bars must be at least 1", n)
		}
		if s.From < 0 || s.From > 1.5 || s.To < 0 || s.To > 1.5 {
			bad("sections.%s: from and to must be 0 to 1.5", n)
		}
		if strings.TrimSpace(s.Chords) == "" {
			bad("sections.%s.chords is empty", n)
		}
	}
	for _, n := range keysOf(m.Tracks) {
		t := m.Tracks[n]
		ranges("tracks."+n+".", t.fields())
		kinds := 0
		for _, on := range []bool{t.Instrument != "", t.Drum > 0, t.Sound != ""} {
			if on {
				kinds++
			}
		}
		if kinds != 1 {
			bad("tracks.%s needs exactly one of instrument, drum or sound", n)
		}
		if t.Kit != "" && t.Drum == 0 {
			bad("tracks.%s.kit needs drum, the key to play in that kit", n)
		}
		if !regexp.MustCompile(`^[\w-]+$`).MatchString(t.Stem) {
			bad("tracks.%s.stem must be a simple name such as calm or combat", n)
		}
		for p := range t.Parts {
			if _, ok := m.Sections[p]; !ok {
				bad("tracks.%s.parts.%s: no such section", n, p)
			}
		}
	}
	if len(errs) == 0 {
		for _, n := range keysOf(m.Tracks) {
			if _, err := m.notes(n, 1); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

var noteRE = regexp.MustCompile(`^([A-G][#b]?)(-?\d)$`)
var chordRE = regexp.MustCompile(`^([A-G][#b]?)(m7|m|maj7|7|dim|sus4|sus2|5|)$`)
var degreeRE = regexp.MustCompile(`^([#b]?)(\d+)$`)

func noteNumber(s string) (int, error) {
	m := noteRE.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("%q is not a note such as D2", s)
	}
	root, _, err := parseKey(m[1] + " major")
	if err != nil {
		return 0, err
	}
	o, _ := strconv.Atoi(m[2])
	return 12*(o+1) + root, nil
}

type chord struct {
	root  int
	tones []int       // intervals above the root
	scale map[int]int // degree 1-7 -> interval
}

func (m *Music) chord(s string) (chord, error) {
	g := chordRE.FindStringSubmatch(s)
	if g == nil {
		return chord{}, fmt.Errorf("%q is not a chord such as Dm, Bb, A7, Edim, Gsus4", s)
	}
	root, major, err := parseKey(g[1] + " major")
	if err != nil {
		return chord{}, err
	}
	tones := map[string][]int{"": {0, 4, 7}, "m": {0, 3, 7}, "7": {0, 4, 7, 10}, "m7": {0, 3, 7, 10}, "maj7": {0, 4, 7, 11}, "dim": {0, 3, 6}, "sus4": {0, 5, 7}, "sus2": {0, 2, 7}, "5": {0, 7}}[g[2]]
	base := major
	if strings.HasPrefix(g[2], "m") && g[2] != "maj7" || g[2] == "dim" {
		base = scales["minor"]
	}
	c := chord{root, tones, map[int]int{}}
	kr, ks, _ := parseKey(m.Key)
	at := slices.Index(ks, ((root-kr)%12+12)%12)
	for d := range 7 {
		c.scale[d+1] = base[d]
		if at >= 0 { // passing notes come from the key
			c.scale[d+1] = ((ks[(at+d)%7]-ks[at])%12 + 12) % 12
		}
	}
	for i, d := range []int{1, 3, 5, 7} { // chord tones come from the chord
		if i < len(tones) && g[2] != "5" {
			c.scale[d] = tones[i]
		}
	}
	return c, nil
}

// notes turns a track's patterns into timed notes.
//
// A pattern is bars split by "|", each split into equal steps by spaces, repeating to fill
// the section. Steps: . rest, - hold, 1..15 scale degree above the chord root, c whole chord,
// D4 exact note, x drum hit. Suffixes: ^ octave up, _ octave down, ! accent, ? ghost.
// A comma stacks notes: 1,5,8.
func (m *Music) notes(name string, take int) ([]note, error) {
	t := m.Tracks[name]
	h := fnv.New64a()
	h.Write([]byte(name))
	rng := rand.New(rand.NewPCG(uint64(m.Seed), h.Sum64()+uint64(take)*0x9E3779B97F4A7C15))
	low := 48
	if t.Low != "" {
		var err error
		if low, err = noteNumber(t.Low); err != nil {
			return nil, fmt.Errorf("tracks.%s.low: %w", name, err)
		}
	}
	gate := t.Gate
	if gate == 0 {
		gate = 0.95
	}
	above := func(pc int) int { return low + ((pc-low)%12+12)%12 }
	barLen := float64(m.Beats) * 60 / m.Tempo
	var out []note
	var held []int // notes that "-" extends
	bar0 := 0
	for _, sn := range m.Order {
		s := m.Sections[sn]
		chords := strings.Fields(s.Chords)
		pattern := strings.TrimSpace(t.Parts[sn])
		held = nil
		for b := range s.Bars {
			where := func(err error) error {
				return fmt.Errorf("tracks.%s, section %s, bar %d: %w", name, sn, b+1, err)
			}
			c, err := m.chord(chords[b%len(chords)])
			if err != nil {
				return nil, where(err)
			}
			if pattern == "" {
				continue
			}
			bars := strings.Split(pattern, "|")
			steps := strings.Fields(bars[b%len(bars)])
			if len(steps) == 0 {
				return nil, where(errors.New("empty bar; write . for a silent bar"))
			}
			for i, tok := range steps {
				pos := float64(i) / float64(len(steps))
				start := (float64(bar0+b) + pos) * barLen
				step := barLen / float64(len(steps))
				if tok == "." {
					held = nil
					continue
				}
				if tok == "-" {
					for _, k := range held {
						out[k].end = start + step*gate
					}
					continue
				}
				held = nil
				level := s.From + (s.To-s.From)*(float64(b)+pos)/float64(s.Bars)
				beat := pos * float64(m.Beats)
				vel := 0.72 * level
				if i == 0 {
					vel *= 1.1
				} else if beat != math.Floor(beat) {
					vel *= 0.88
				}
				shift := rng.NormFloat64() * 0.007 * m.Humanize
				for _, part := range strings.Split(tok, ",") {
					v, oct := vel, 0
					core := strings.TrimRight(part, "!?^_")
					for _, r := range part[len(core):] {
						switch r {
						case '!':
							v *= 1.3
						case '?':
							v *= 0.6
						case '^':
							oct += 12
						case '_':
							oct -= 12
						}
					}
					v = math.Max(0.02, math.Min(1, v*(1+rng.NormFloat64()*0.09*m.Humanize)))
					var ks []int
					if t.Instrument == "" {
						if core != "x" {
							return nil, where(fmt.Errorf("%q: drum and sound tracks only use x . -", tok))
						}
						ks = []int{t.Drum}
						oct = 0
					} else if core == "c" {
						for _, iv := range c.tones {
							ks = append(ks, above(c.root+iv))
						}
					} else if g := degreeRE.FindStringSubmatch(core); g != nil {
						d, _ := strconv.Atoi(g[2])
						if d < 1 || d > 15 {
							return nil, where(fmt.Errorf("%q: degrees go from 1 to 15", tok))
						}
						ks = []int{above(c.root) + (d-1)/7*12 + c.scale[(d-1)%7+1] + strings.Count(g[1], "#") - strings.Count(g[1], "b")}
					} else if k, err := noteNumber(core); err == nil {
						ks = []int{k}
					} else {
						return nil, where(fmt.Errorf("cannot read step %q", tok))
					}
					for _, k := range ks {
						if k+oct < 0 || k+oct > 127 {
							return nil, where(fmt.Errorf("%q is outside the playable range", tok))
						}
						held = append(held, len(out))
						out = append(out, note{start + shift, start + step*gate, k + oct, v})
					}
				}
			}
		}
		bar0 += s.Bars
	}
	slices.SortStableFunc(out, func(a, b note) int { return int(math.Copysign(1, a.start-b.start)) * b2i(a.start != b.start) })
	last := map[int]int{} // a late note-off must not cut the next note on the same key
	for i, n := range out {
		if j, ok := last[n.key]; ok {
			out[j].end = math.Min(out[j].end, n.start-0.004)
		}
		out[i].end = math.Max(n.end, n.start+0.02)
		last[n.key] = i
	}
	return out, nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (m *Music) seconds() float64 {
	bars := 0
	for _, s := range m.Order {
		bars += m.Sections[s].Bars
	}
	return float64(bars*m.Beats) * 60 / m.Tempo
}

// fontPath looks beside the recipe, then in soundfonts/ beside the program and here.
func (m *Music) fontPath() (string, error) {
	exe, _ := os.Executable()
	for _, p := range []string{resolve(m.dir, m.SoundFont), filepath.Join(filepath.Dir(exe), "soundfonts", m.SoundFont), filepath.Join("soundfonts", m.SoundFont)} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("SoundFont %q not found; put it in a soundfonts folder beside the sfx program (see README)", m.SoundFont)
}

func (m *Music) font() (*meltysynth.SoundFont, string, error) {
	p, err := m.fontPath()
	if err != nil {
		return nil, "", err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, "", err
	}
	h := sha256.Sum256(b)
	sum := hex.EncodeToString(h[:])
	sf, err := meltysynth.NewSoundFont(strings.NewReader(string(b)))
	return sf, sum, err
}

// slot reads "19" (bank 0) or "128:3" (bank:program).
func slot(name string) (bank, program int, ok bool) {
	if b, p, both := strings.Cut(name, ":"); both {
		bank, err := strconv.Atoi(b)
		program, err2 := strconv.Atoi(p)
		return bank, program, err == nil && err2 == nil
	}
	program, err := strconv.Atoi(name)
	return 0, program, err == nil
}

func findPreset(sf *meltysynth.SoundFont, name string) (*meltysynth.Preset, error) {
	bank, num, ok := slot(name)
	for _, p := range sf.Presets {
		if ok && int(p.BankNumber) == bank && int(p.PatchNumber) == num || !ok && strings.EqualFold(p.Name, name) {
			return p, nil
		}
	}
	return nil, fmt.Errorf("no instrument %q in this SoundFont (list them: sfx instruments)", name)
}

// findKit finds a drum kit by name or program number; "" is the standard one.
func findKit(sf *meltysynth.SoundFont, name string) (*meltysynth.Preset, error) {
	if _, _, ok := slot(name); ok && !strings.Contains(name, ":") || name == "" {
		name = "128:" + cmp.Or(name, "0")
	}
	p, err := findPreset(sf, name)
	if err != nil && name == "128:0" {
		return nil, errors.New("this SoundFont has no standard drum kit (128:0); name one with kit (list them: sfx instruments)")
	}
	if err == nil && p.BankNumber != 128 {
		return nil, fmt.Errorf("%q is not a drum kit; kits are the 128: entries in sfx instruments", name)
	}
	return p, err
}

const preroll = SR / 2 // room for humanised notes that start just before the loop

// renderStems returns the loop as separately mixed groups that add up to the full music.
func (m *Music) renderStems(take int) (map[string]*Audio, error) {
	sf, sum, err := m.font()
	if err != nil {
		return nil, err
	}
	if m.SHA != "" && m.SHA != sum {
		return nil, fmt.Errorf("%s differs from the one this music was made with; set soundfont_sha256=%s to accept it", m.SoundFont, sum)
	}
	n := int(math.Round(m.seconds() * SR))
	names := keysOf(m.Tracks)
	dry, wet := map[string]*Audio{}, map[string]*Audio{}
	type result struct {
		a   *Audio
		err error
	}
	// Tracks render side by side but are added in name order, so sums stay reproducible.
	// A slot is freed only once its track is mixed, which limits memory for long pieces.
	slots := make(chan struct{}, min(8, runtime.NumCPU()))
	done := make([]chan result, len(names))
	for i := range done {
		done[i] = make(chan result, 1)
	}
	go func() {
		for i, name := range names {
			slots <- struct{}{}
			go func() {
				a, err := m.renderTrack(sf, name, take, n)
				done[i] <- result{a, err}
			}()
		}
	}()
	var errs []error
	for i, name := range names {
		r := <-done[i]
		if r.err != nil {
			errs = append(errs, fmt.Errorf("tracks.%s: %w", name, r.err))
		} else if len(errs) == 0 {
			t := m.Tracks[name]
			if dry[t.Stem] == nil {
				dry[t.Stem], wet[t.Stem] = &Audio{}, &Audio{}
			}
			var wg sync.WaitGroup
			wg.Go(func() { mixInto(dry[t.Stem], r.a, 0, 1) })
			wg.Go(func() { mixInto(wet[t.Stem], r.a, 0, t.Send*m.Room) })
			wg.Wait()
		}
		<-slots
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	stems := keysOf(dry)
	mixed := make([]*Audio, len(stems))
	var wg sync.WaitGroup
	for i, s := range stems {
		wg.Go(func() { mixed[i] = m.finishStem(dry[s], wet[s], n) })
	}
	wg.Wait()
	out := map[string]*Audio{}
	for i, s := range stems {
		out[s] = mixed[i]
	}
	return out, nil
}

// finishStem adds the room echo and wraps the tail around the loop.
func (m *Music) finishStem(dry, send *Audio, n int) *Audio {
	w := roomEcho(send, m.style.RoomSize, m.style.RoomDamp)
	mixInto(w, dry, 0, 1/0.35)
	a := &Audio{}
	if m.Loop {
		// Fold everything past the end back onto the start, and early notes onto the end.
		// All processing so far is linear, so this equals a loop that has always been playing.
		a.grow(n)
		for i := range w.L {
			k := ((i-preroll)%n + n) % n
			a.L[k] += 0.35 * w.L[i]
			a.R[k] += 0.35 * w.R[i]
		}
	} else {
		a.grow(len(w.L) - preroll)
		mixInto(a, &Audio{w.L[preroll:], w.R[preroll:]}, 0, 0.35)
	}
	return a
}

func mixInto(dst, src *Audio, at int, g float64) {
	dst.grow(at + len(src.L))
	for i := range src.L {
		dst.L[at+i] += src.L[i] * g
		dst.R[at+i] += src.R[i] * g
	}
}

func (m *Music) renderTrack(sf *meltysynth.SoundFont, name string, take, n int) (*Audio, error) {
	t := m.Tracks[name]
	notes, err := m.notes(name, take)
	if err != nil {
		return nil, err
	}
	a := &Audio{}
	a.grow(n + preroll + 5*SR)
	at := func(sec float64) int { return max(0, preroll+int(sec*SR)) }
	if t.Sound != "" {
		r, err := loadRecipe(resolve(m.dir, t.Sound))
		if err != nil {
			return nil, err
		}
		var hits []*Audio
		for v := 1; v <= 4; v++ {
			h, err := r.render(v)
			if err != nil {
				return nil, err
			}
			hits = append(hits, h)
		}
		for i, x := range notes {
			mixInto(a, hits[i%4], max(0, at(x.start)-int(r.Impact*SR)), x.vel*x.vel)
		}
	} else {
		set := meltysynth.NewSynthesizerSettings(SR)
		set.EnableReverbAndChorus = false
		set.MaximumPolyphony = 128
		s, err := meltysynth.NewSynthesizer(sf, set)
		if err != nil {
			return nil, err
		}
		ch := int32(9)
		if t.Instrument != "" {
			p, err := findPreset(sf, t.Instrument)
			if err != nil {
				return nil, err
			}
			if p.BankNumber < 128 {
				ch = 0
				s.ProcessMidiMessage(ch, 0xB0, 0, p.BankNumber)
			}
			s.ProcessMidiMessage(ch, 0xC0, p.PatchNumber, 0)
		} else {
			p, err := findKit(sf, t.Kit)
			if err != nil {
				return nil, err
			}
			s.ProcessMidiMessage(ch, 0xC0, p.PatchNumber, 0)
		}
		type event struct{ at, key, vel int }
		var ev []event
		for _, x := range notes {
			ev = append(ev, event{at(x.start), x.key, max(1, int(x.vel*127))}, event{at(x.end), x.key, 0})
		}
		slices.SortStableFunc(ev, func(a, b event) int {
			if a.at != b.at {
				return a.at - b.at
			}
			return a.vel - b.vel
		})
		l, r := make([]float32, len(a.L)), make([]float32, len(a.L))
		pos := 0
		for _, e := range ev {
			if e.at > pos {
				s.Render(l[pos:e.at], r[pos:e.at])
				pos = e.at
			}
			s.NoteOn(ch, int32(e.key), int32(e.vel)) // velocity 0 is note-off
		}
		s.Render(l[pos:], r[pos:])
		for i := range l {
			a.L[i], a.R[i] = float64(l[i]), float64(r[i])
		}
	}
	for _, c := range [][]float64{a.L, a.R} {
		var hp, lp svf
		hp.set(math.Max(t.LowCut, 25), 0.7)
		lp.set(t.HighCut, 0.7)
		for i, v := range c {
			_, _, v = hp.run(v)
			if t.HighCut > 0 {
				v, _, _ = lp.run(v)
			}
			c[i] = v
		}
	}
	loud := loudest(a, SR*2/5)
	if loud == 0 {
		return a, nil // no parts, or a silent one
	}
	th := (t.Pan + 1) * math.Pi / 4
	g := t.Volume * 0.1 / loud
	gl, gr := g*math.Cos(th)*math.Sqrt2, g*math.Sin(th)*math.Sqrt2
	for i := range a.L {
		a.L[i] *= gl
		a.R[i] *= gr
	}
	return a, nil
}

// loudest is the highest RMS over any window of w samples.
func loudest(a *Audio, w int) float64 {
	sum, best := 0.0, 0.0
	for i := range a.L {
		sum += a.L[i]*a.L[i] + a.R[i]*a.R[i]
		if i >= w {
			sum -= a.L[i-w]*a.L[i-w] + a.R[i-w]*a.R[i-w]
		}
		best = math.Max(best, sum)
	}
	return math.Sqrt(best / float64(2*w))
}

func (m *Music) render(take int) (*Audio, error) {
	mix, _, err := m.mixdown(take)
	return mix, err
}

// mixdown returns the finished mix, and stems at matching level but without glue, so a
// game can fade them in and out.
func (m *Music) mixdown(take int) (*Audio, map[string]*Audio, error) {
	stems, err := m.renderStems(take)
	if err != nil {
		return nil, nil, err
	}
	mix := &Audio{}
	for _, s := range keysOf(stems) {
		mixInto(mix, stems[s], 0, 1)
	}
	p := mix.peak()
	if p == 0 {
		return nil, nil, errors.New("the music is silent, check volumes and parts")
	}
	ceil := math.Pow(10, m.PeakDB/20)
	for i := range mix.L {
		for _, c := range [][]float64{mix.L, mix.R} {
			c[i] /= p
			if m.Glue > 0 { // no memory between samples, so the loop join stays exact
				c[i] = math.Tanh(c[i]*m.Glue) / math.Tanh(m.Glue)
			}
			c[i] *= ceil
		}
	}
	top := p
	for _, s := range stems {
		top = math.Max(top, s.peak())
	}
	for _, s := range stems {
		for i := range s.L {
			s.L[i] *= ceil / top
			s.R[i] *= ceil / top
		}
	}
	return mix, stems, nil
}

func (m *Music) save(path string) error {
	dir := filepath.Dir(path)
	if relTo(m.dir, dir) != "." {
		if m.Style != "" {
			m.Style = relTo(dir, resolve(m.dir, m.Style))
		}
		if p := resolve(m.dir, m.SoundFont); exists(p) {
			m.SoundFont = relTo(dir, p)
		}
		for k, t := range m.Tracks {
			if t.Sound != "" {
				t.Sound = relTo(dir, resolve(m.dir, t.Sound))
				m.Tracks[k] = t
			}
		}
		m.dir = dir
	}
	return writeJSON(path, m)
}
