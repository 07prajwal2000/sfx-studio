package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

//go:embed presets/*.json
var presetFS embed.FS

// Recipe is the source of truth for a sound: same recipe, same samples.
type Recipe struct {
	Version  int              `json:"version"`
	Action   string           `json:"action"`
	Material string           `json:"material"`
	Weight   float64          `json:"weight"`
	Force    float64          `json:"force"`
	Seed     int64            `json:"seed"`
	Vary     float64          `json:"vary"`
	Impact   float64          `json:"impact"`
	Room     float64          `json:"room"`
	PeakDB   float64          `json:"peak_db"`
	Style    string           `json:"style,omitempty"`
	Layers   map[string]Layer `json:"layers"`

	dir   string // folder that style and sample paths are relative to
	style Style
}

type Layer struct {
	Source      string  `json:"source"`
	At          float64 `json:"at"`
	Gain        float64 `json:"gain"`
	Pan         float64 `json:"pan,omitempty"`
	Attack      float64 `json:"attack,omitempty"`
	Hold        float64 `json:"hold,omitempty"`
	Decay       float64 `json:"decay"`
	Wave        string  `json:"wave,omitempty"`
	Freq        float64 `json:"freq,omitempty"`
	FreqEnd     float64 `json:"freq_end,omitempty"`
	Tuned       bool    `json:"tuned,omitempty"`
	Jitter      float64 `json:"jitter,omitempty"`
	Tremolo     float64 `json:"tremolo,omitempty"`
	TremoloRate float64 `json:"tremolo_rate,omitempty"`
	Filter      string  `json:"filter,omitempty"`
	Cutoff      float64 `json:"cutoff,omitempty"`
	CutoffEnd   float64 `json:"cutoff_end,omitempty"`
	Sweep       string  `json:"sweep,omitempty"`
	Q           float64 `json:"q,omitempty"`
	Density     float64 `json:"density,omitempty"`
	Spread      float64 `json:"spread,omitempty"`
	Material    string  `json:"material,omitempty"`
	Drive       float64 `json:"drive,omitempty"`
	File        string  `json:"file,omitempty"`
	Start       float64 `json:"start,omitempty"`
	End         float64 `json:"end,omitempty"`
	Pitch       float64 `json:"pitch,omitempty"`
	Reverse     bool    `json:"reverse,omitempty"`
}

// Style is shared by every sound in one game.
type Style struct {
	Key        string  `json:"key"`
	Brightness float64 `json:"brightness"`
	RoomSize   float64 `json:"room_size"`
	RoomDamp   float64 `json:"room_damp"`
}

var defaultStyle = Style{Key: "D minor", Brightness: 0.42, RoomSize: 0.5, RoomDamp: 0.55}

func (l *Layer) UnmarshalJSON(b []byte) error {
	type plain Layer
	p := plain{Gain: 1, Decay: 0.2}
	if err := strict(b, &p); err != nil {
		return err
	}
	*l = Layer(p)
	return nil
}

func strict(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

type field struct {
	name   string
	val    float64
	lo, hi float64
	doc    string
}

func (r *Recipe) fields() []field {
	return []field{
		{"weight", r.Weight, 0, 1, "0 light and small, 0.5 neutral, 1 heavy: lower and longer"},
		{"force", r.Force, 0, 1, "0 gentle, 0.5 neutral, 1 violent: brighter and grittier"},
		{"vary", r.Vary, 0, 1, "how much takes 2, 3, ... differ from take 1"},
		{"impact", r.Impact, 0, 5, "seconds into the file where the action lands; align it to your animation frame"},
		{"room", r.Room, 0, 1, "amount of the style's shared room echo"},
		{"peak_db", r.PeakDB, -40, 0, "loudest sample, in dBFS"},
	}
}

func (l *Layer) fields() []field {
	return []field{
		{"at", l.At, -5, 20, "start in seconds relative to impact; negative is before it"},
		{"gain", l.Gain, 0, 4, "layer level (every layer is normalised first)"},
		{"pan", l.Pan, -1, 1, "-1 left, 1 right"},
		{"attack", l.Attack, 0, 10, "fade-in seconds"},
		{"hold", l.Hold, 0, 10, "seconds at full level (sample: 0 = whole clip)"},
		{"decay", l.Decay, 0.001, 20, "fade-out seconds"},
		{"freq", l.Freq, 0, 20000, "Hz: tone, modal, pluck, bubbles"},
		{"freq_end", l.FreqEnd, 0, 20000, "Hz the tone glides to; 0 = no glide"},
		{"jitter", l.Jitter, 0, 24, "tone: random pitch wobble in semitones, for growls"},
		{"tremolo", l.Tremolo, 0, 1, "loudness flutter depth, for wings and growls"},
		{"tremolo_rate", l.TremoloRate, 0, 200, "flutters per second"},
		{"cutoff", l.Cutoff, 0, 20000, "filter Hz (grains: their centre pitch)"},
		{"cutoff_end", l.CutoffEnd, 0, 20000, "filter Hz to sweep to; 0 = no sweep"},
		{"q", l.Q, 0, 30, "filter resonance; 0 = default 0.7"},
		{"density", l.Density, 0, 5000, "grains, bubbles: events per second"},
		{"spread", l.Spread, 0, 4, "grains, bubbles: random pitch spread in octaves"},
		{"drive", l.Drive, 0, 1, "saturation"},
		{"start", l.Start, 0, 3600, "sample: trim start seconds"},
		{"end", l.End, 0, 3600, "sample: trim end seconds; 0 = to the end"},
		{"pitch", l.Pitch, -48, 48, "sample: semitones"},
	}
}

var choices = map[string][]string{
	"source": {"noise", "tone", "modal", "pluck", "grains", "bubbles", "sample"},
	"wave":   {"", "sine", "triangle", "saw", "square"},
	"filter": {"", "low", "high", "band"},
	"sweep":  {"", "time", "env"},
}

func (r *Recipe) validate() error {
	var errs []error
	bad := func(f string, a ...any) { errs = append(errs, fmt.Errorf(f, a...)) }
	ranges := func(prefix string, fs []field) {
		for _, f := range fs {
			if f.val < f.lo || f.val > f.hi {
				bad("%s%s is %g, must be %g to %g", prefix, f.name, f.val, f.lo, f.hi)
			}
		}
	}
	choice := func(name, kind, v string, opts []string) {
		if !slices.Contains(opts, v) {
			bad("%s is %q, must be one of: %s", name, v, strings.Trim(strings.Join(opts, ", "), ", "))
		}
	}
	if r.Version != 1 {
		bad("version is %d, this tool reads version 1", r.Version)
	}
	choice("material", "", r.Material, materialNames())
	ranges("", r.fields())
	if len(r.Layers) == 0 {
		bad("layers is empty, a sound needs at least one layer")
	}
	for _, name := range r.layerNames() {
		l, p := r.Layers[name], "layers."+name+"."
		choice(p+"source", "", l.Source, choices["source"])
		choice(p+"wave", "", l.Wave, choices["wave"])
		choice(p+"filter", "", l.Filter, choices["filter"])
		choice(p+"sweep", "", l.Sweep, choices["sweep"])
		choice(p+"material", "", l.Material, append([]string{"", "auto"}, materialNames()...))
		ranges(p, l.fields())
		if r.Impact+l.At < -1e-9 {
			bad("%sat is %g, which starts before the file does; raise impact to at least %g", p, l.At, -l.At)
		}
		need := func(ok bool, what string) {
			if !ok {
				bad("%s%s is required for source %q", p, what, l.Source)
			}
		}
		switch l.Source {
		case "tone", "modal", "pluck":
			need(l.Freq >= 10, "freq (10 Hz or more)")
		case "bubbles":
			need(l.Freq >= 10, "freq (10 Hz or more)")
			need(l.Density > 0, "density")
		case "grains":
			need(l.Cutoff >= 10, "cutoff (10 Hz or more)")
			need(l.Density > 0, "density")
		case "sample":
			need(l.File != "", "file")
			if l.End != 0 && l.End <= l.Start {
				bad("%send must be after start", p)
			}
		}
		if l.Filter != "" && l.Cutoff < 10 {
			bad("%scutoff must be 10 Hz or more when filter is set", p)
		}
		if l.Sweep == "env" && l.CutoffEnd == 0 {
			bad("%scutoff_end is required when sweep is env", p)
		}
		if l.Tremolo > 0 && l.TremoloRate == 0 {
			bad("%stremolo_rate is required when tremolo is set", p)
		}
	}
	return errors.Join(errs...)
}

func (r *Recipe) layerNames() []string {
	var n []string
	for k := range r.Layers {
		n = append(n, k)
	}
	slices.Sort(n) // fixed order keeps float sums reproducible
	return n
}

func (s Style) validate() error {
	if _, _, err := parseKey(s.Key); err != nil {
		return err
	}
	for n, v := range map[string]float64{"brightness": s.Brightness, "room_size": s.RoomSize, "room_damp": s.RoomDamp} {
		if v < 0 || v > 1 {
			return fmt.Errorf("%s is %g, must be 0 to 1", n, v)
		}
	}
	return nil
}

func parseRecipe(b []byte, dir string) (*Recipe, error) {
	r := &Recipe{Weight: 0.5, Force: 0.5, PeakDB: -1, dir: dir, style: defaultStyle}
	if err := strict(b, r); err != nil {
		return nil, err
	}
	if err := r.validate(); err != nil {
		return nil, err
	}
	var err error
	if r.style, err = loadStyle(dir, r.Style); err != nil {
		return nil, err
	}
	return r, nil
}

func loadStyle(dir, name string) (Style, error) {
	s := defaultStyle
	if name == "" {
		return s, nil
	}
	b, err := os.ReadFile(resolve(dir, name))
	if err != nil {
		return s, fmt.Errorf("style: %w", err)
	}
	if err = strict(b, &s); err == nil {
		err = s.validate()
	}
	if err != nil {
		return s, fmt.Errorf("%s: %w", name, err)
	}
	return s, nil
}

// Doc is either kind of recipe file: a *Recipe (one sound) or *Music.
type Doc interface {
	render(take int) (*Audio, error)
	save(path string) error
}

func parseDoc(b []byte, dir string) (Doc, error) {
	var k struct{ Kind string }
	if err := json.Unmarshal(b, &k); err != nil {
		return nil, err
	}
	if k.Kind == "font" {
		return nil, errors.New("this is a SoundFont recipe; build it with: sfx font")
	}
	if k.Kind == "music" {
		m, err := parseMusic(b, dir)
		if err != nil {
			return nil, err
		}
		return m, nil
	}
	r, err := parseRecipe(b, dir)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func loadDoc(path string) (Doc, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	d, err := parseDoc(b, filepath.Dir(path))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return d, nil
}

func loadRecipe(path string) (*Recipe, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	r, err := parseRecipe(b, filepath.Dir(path))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

func (r *Recipe) path(p string) string { return resolve(r.dir, p) }

func resolve(dir, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(dir, filepath.FromSlash(p))
}

// relTo expresses p relative to dir, or absolute when that is impossible (another drive).
func relTo(dir, p string) string {
	d, _ := filepath.Abs(dir)
	a, _ := filepath.Abs(p)
	if rel, err := filepath.Rel(d, a); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(a)
}

// save writes the recipe, keeping style and sample links valid if the folder changed.
func (r *Recipe) save(path string) error {
	dir := filepath.Dir(path)
	if relTo(r.dir, dir) != "." {
		if r.Style != "" {
			r.Style = relTo(dir, r.path(r.Style))
		}
		for k, l := range r.Layers {
			if font, ref, ok := splitFontRef(l.File); ok {
				if exists(r.path(font)) { // otherwise it is found in soundfonts/, from anywhere
					l.File = relTo(dir, r.path(font)) + "#" + ref
					r.Layers[k] = l
				}
			} else if l.File != "" {
				l.File = relTo(dir, r.path(l.File))
				r.Layers[k] = l
			}
		}
		r.dir = dir
	}
	return writeJSON(path, r)
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// edit applies path=value changes. A null value deletes, e.g. layers.wet=null.
func edit(doc any, changes []string) ([]byte, error) {
	b, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	var root map[string]any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if err := d.Decode(&root); err != nil {
		return nil, err
	}
	for _, c := range changes {
		path, raw, ok := strings.Cut(c, "=")
		if !ok {
			return nil, fmt.Errorf("%q is not path=value", c)
		}
		var v any
		if json.Unmarshal([]byte(raw), &v) == nil {
			if v != nil {
				v = json.RawMessage(raw)
			}
		} else {
			v = raw // plain words need no quotes
		}
		keys, m := strings.Split(path, "."), root
		for i, k := range keys[:len(keys)-1] {
			switch next := m[k].(type) {
			case map[string]any:
				m = next
			case json.RawMessage: // set as a whole object earlier in this call
				var n map[string]any
				if json.Unmarshal(next, &n) != nil {
					return nil, fmt.Errorf("%s is not an object", strings.Join(keys[:i+1], "."))
				}
				m[k], m = n, n
			case nil:
				n := map[string]any{}
				m[k], m = n, n
			default:
				return nil, fmt.Errorf("%s is not an object", strings.Join(keys[:i+1], "."))
			}
		}
		last := keys[len(keys)-1]
		if v == nil {
			if _, ok := m[last]; !ok {
				return nil, fmt.Errorf("%s does not exist", path)
			}
			delete(m, last)
		} else {
			m[last] = v
		}
	}
	return json.Marshal(root)
}

func (r *Recipe) edit(changes []string) (*Recipe, error) {
	b, err := edit(r, changes)
	if err != nil {
		return nil, err
	}
	return parseRecipe(b, r.dir)
}

func actions() []string {
	es, _ := presetFS.ReadDir("presets")
	var out []string
	for _, e := range es {
		out = append(out, strings.TrimSuffix(e.Name(), ".json"))
	}
	return out
}

var scales = map[string][]int{
	"major":          {0, 2, 4, 5, 7, 9, 11},
	"minor":          {0, 2, 3, 5, 7, 8, 10},
	"harmonic-minor": {0, 2, 3, 5, 7, 8, 11},
	"phrygian":       {0, 1, 3, 5, 7, 8, 10},
}

func parseKey(key string) (int, []int, error) {
	roots := map[string]int{"C": 0, "C#": 1, "Db": 1, "D": 2, "D#": 3, "Eb": 3, "E": 4, "F": 5, "F#": 6, "Gb": 6, "G": 7, "G#": 8, "Ab": 8, "A": 9, "A#": 10, "Bb": 10, "B": 11}
	n, s, _ := strings.Cut(key, " ")
	root, ok := roots[n]
	if !ok || scales[s] == nil {
		return 0, nil, fmt.Errorf(`key is %q, must look like "D minor" (major, minor, harmonic-minor, phrygian)`, key)
	}
	return root, scales[s], nil
}

// snap moves f to the nearest note of the key.
func snap(f float64, key string) float64 {
	root, scale, err := parseKey(key)
	if err != nil {
		return f
	}
	m := 69 + 12*math.Log2(f/440)
	best := math.Inf(1)
	for n := int(m) - 3; n <= int(m)+3; n++ {
		if slices.Contains(scale, ((n-root)%12+12)%12) && math.Abs(float64(n)-m) < math.Abs(best-m) {
			best = float64(n)
		}
	}
	return 440 * math.Pow(2, (best-69)/12)
}
