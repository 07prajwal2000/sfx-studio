package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sinshu/go-meltysynth/meltysynth"
)

// splitFontRef reads "my.sf2#Zombies:40-45": a font, an instrument and keys.
func splitFontRef(s string) (font, ref string, ok bool) {
	font, ref, ok = strings.Cut(s, "#")
	return font, ref, ok && strings.HasSuffix(strings.ToLower(font), ".sf2")
}

type cachedFont struct {
	sf   *meltysynth.SoundFont
	time time.Time
}

var fonts = struct {
	sync.Mutex
	m map[string]cachedFont
}{m: map[string]cachedFont{}}

// openFont keeps fonts in memory until the file changes.
func openFont(dir, font string) (*meltysynth.SoundFont, error) {
	m := &Music{SoundFont: font, dir: dir}
	path, err := m.fontPath()
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	fonts.Lock()
	defer fonts.Unlock()
	c, ok := fonts.m[path]
	if !ok || !c.time.Equal(st.ModTime()) {
		if c.sf, _, err = m.font(); err != nil {
			return nil, err
		}
		c.time = st.ModTime()
		fonts.m[path] = c
	}
	return c.sf, nil
}

// regions lists what one key of a preset plays.
func regions(p *meltysynth.Preset, key int32) (out []*meltysynth.InstrumentRegion) {
	for _, pr := range p.Regions {
		if key < pr.GetKeyRangeStart() || key > pr.GetKeyRangeEnd() {
			continue
		}
		for _, r := range pr.Instrument.Regions {
			if key >= r.GetKeyRangeStart() && key <= r.GetKeyRangeEnd() {
				out = append(out, r)
			}
		}
	}
	return out
}

// asStored returns a kit sound made by this tool exactly as it was recorded: the synthesizer's
// filter never fully opens, which dulls bright sounds. It returns nil if the synthesizer is needed.
func asStored(sf *meltysynth.SoundFont, p *meltysynth.Preset, key int32) *Audio {
	rs := regions(p, key)
	if sf.Info.Tools != "sfx-studio" || p.BankNumber != 128 || len(rs) < 1 || len(rs) > 2 {
		return nil
	}
	var ch [][]float64
	for _, r := range rs {
		if r.GetSampleModes() != 0 || r.GetRootKey() != key || r.GetCoarseTune() != 0 || r.GetFineTune() != 0 ||
			r.GetInitialAttenuation() != 0 || r.Sample.SampleRate != SR || len(rs) == 2 && math.Abs(float64(r.GetPan())) != 50 {
			return nil
		}
		x := make([]float64, 0, r.GetSampleEnd()-r.GetSampleStart())
		for _, v := range sf.WaveData[r.GetSampleStart():r.GetSampleEnd()] {
			x = append(x, float64(v)/32768)
		}
		ch = append(ch, x)
	}
	if len(ch) == 1 {
		return &Audio{L: ch[0], R: append([]float64(nil), ch[0]...)}
	}
	if rs[0].GetPan() > 0 {
		ch[0], ch[1] = ch[1], ch[0]
	}
	if len(ch[0]) != len(ch[1]) {
		return nil
	}
	return &Audio{L: ch[0], R: ch[1]}
}

// fontClip plays one key of a SoundFont. With a key range, each take gets the next key.
func fontClip(dir, font, ref string, take int) (*Audio, error) {
	i := strings.LastIndex(ref, ":")
	if i < 1 {
		return nil, fmt.Errorf("%q must look like Zombies:40 or Zombies:40-45", ref)
	}
	name := ref[:i]
	from, to, ranged := strings.Cut(ref[i+1:], "-")
	lo, err := strconv.Atoi(from)
	hi := lo
	if err == nil && ranged {
		hi, err = strconv.Atoi(to)
	}
	if err != nil || lo < 0 || hi > 127 || hi < lo {
		return nil, fmt.Errorf("%q must end in a key from 0 to 127, or a range such as 40-45", ref)
	}
	key := int32(lo + (max(1, take)-1)%(hi-lo+1))

	sf, err := openFont(dir, font)
	if err != nil {
		return nil, err
	}
	p, err := findPreset(sf, name)
	if err != nil {
		return nil, err
	}
	if a := asStored(sf, p, key); a != nil {
		return a, nil
	}
	set := meltysynth.NewSynthesizerSettings(SR)
	set.EnableReverbAndChorus = false
	s, err := meltysynth.NewSynthesizer(sf, set)
	if err != nil {
		return nil, err
	}
	ch := int32(0)
	if p.BankNumber == 128 {
		ch = 9
	} else {
		s.ProcessMidiMessage(ch, 0xB0, 0, p.BankNumber)
	}
	s.ProcessMidiMessage(ch, 0xC0, p.PatchNumber, 0)
	s.NoteOn(ch, key, 127)
	a, end, quiet := &Audio{}, 0, 0
	l, r := make([]float32, SR/10), make([]float32, SR/10)
	// ponytail: a pause over 5 s inside one sound ends it; use the sample's length if that ever matters
	for len(a.L) < 300*SR && quiet < 50 {
		s.Render(l, r)
		quiet++
		for i := range l {
			a.L, a.R = append(a.L, float64(l[i])), append(a.R, float64(r[i]))
			if math.Abs(float64(l[i]))+math.Abs(float64(r[i])) > 1e-4 {
				end, quiet = len(a.L), 0
			}
		}
	}
	if end == 0 {
		return nil, fmt.Errorf("%s has no sound on key %d", name, key)
	}
	a.L, a.R = a.L[:end], a.R[:end]
	return a, nil
}
