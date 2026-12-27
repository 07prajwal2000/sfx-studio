package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

const docMark = "<!-- written by sfx-studio -->"

func readmePath(font string) string {
	return strings.TrimSuffix(font, filepath.Ext(font)) + "-README.md"
}

// labels gives each kit sound its file name and folder: a SoundFont only stores 20 letters.
func (f *Font) labels() map[string]string {
	out := map[string]string{}
	for i := range f.Instruments {
		in := &f.Instruments[i]
		for k, s := range in.Kit {
			if n, err := keyNumber(k); err == nil {
				p := filepath.ToSlash(s.File)
				p = strings.TrimSuffix(p, filepath.Ext(p))
				if part := strings.Split(p, "/"); len(part) > 2 {
					p = strings.Join(part[len(part)-2:], "/")
				}
				out[fmt.Sprintf("%s:%d", in.Name, n)] = p
			}
		}
	}
	return out
}

// writeFontDoc lists what a SoundFont holds, with measurements, for people and agents who
// cannot listen to it.
func writeFontDoc(font, out string, labels map[string]string) error {
	if old, err := os.ReadFile(out); err == nil && !strings.HasPrefix(string(old), docMark) || err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("%s exists and was not written by this tool; pick another name", out)
	}
	sf, err := openFont(".", font)
	if err != nil {
		return err
	}
	type sound struct {
		kit  string
		key  int
		name string
		row  string
	}
	var all []*sound
	var melodic, kits strings.Builder
	first := ""
	for _, p := range sf.Presets {
		lo, hi, n := int32(127), int32(0), 0
		for k := int32(0); k < 128; k++ {
			rs := regions(p, k)
			if len(rs) == 0 {
				continue
			}
			lo, hi, n = min(lo, k), max(hi, k), n+1
			if p.BankNumber == 128 {
				s := &sound{kit: p.Name, key: int(k), name: labels[fmt.Sprintf("%s:%d", p.Name, k)]}
				if s.name == "" {
					s.name = strings.TrimSpace(rs[0].Sample.Name)
				}
				if first == "" || labels[first] == "" && labels[fmt.Sprintf("%s:%d", p.Name, k)] != "" {
					first = fmt.Sprintf("%s:%d", p.Name, k)
				}
				all = append(all, s)
			}
		}
		if p.BankNumber == 128 {
			fmt.Fprintf(&kits, "| %s | %d-%d | %d |\n", p.Name, lo, hi, n)
		} else {
			fmt.Fprintf(&melodic, "| %s | %d:%d | %d-%d |\n", p.Name, p.BankNumber, p.PatchNumber, lo, hi)
		}
	}
	var wg sync.WaitGroup
	slots := make(chan int, 8)
	for _, s := range all {
		wg.Add(1)
		slots <- 1
		go func() {
			defer func() { <-slots; wg.Done() }()
			a, err := fontClip(".", font, fmt.Sprintf("%s:%d", s.kit, s.key), 1)
			if err != nil {
				s.row = fmt.Sprintf("| %d | %s | silent | | |\n", s.key, s.name)
				return
			}
			r, _ := analyse(a)
			tone := "very bright"
			for _, t := range []struct {
				below float64
				name  string
			}{{400, "deep"}, {1000, "low"}, {2500, "mid"}, {5000, "bright"}} {
				if r.Brightness < t.below {
					tone = t.name
					break
				}
			}
			s.row = fmt.Sprintf("| %d | %s | %.2f | %.2f | %s, %.0f |\n", s.key, s.name, r.Duration, r.PeakAt, tone, r.Brightness)
		}()
	}
	wg.Wait()

	base := filepath.Base(font)
	var s strings.Builder
	fmt.Fprintf(&s, "%s\n# %s\n\n%d instruments and kits, %d kit sounds. Written by `sfx instruments --soundfont %s -o %s`.\n\n",
		docMark, base, len(sf.Presets), len(all), base, filepath.Base(out))
	s.WriteString("Large file? Read this first part, then search it for a word such as `bite`, `door` or `whoosh`.\n\n")
	s.WriteString("## How to use it\n\nKeep the .sf2 beside your recipe or in a `soundfonts` folder.\n\n")
	if len(all) > 0 {
		kit := first[:strings.LastIndex(first, ":")]
		fmt.Fprintf(&s, "One kit sound as a layer of a sound recipe:\n\n```\nsfx set hit.json layers.body.source=sample \"layers.body.file=%s#%s\"\n```\n\n", base, first)
		s.WriteString("- End with a key range, such as `:36-40`, and each take of `sfx export --takes` uses the next key.\n")
		s.WriteString("- Shape it with `start`, `end`, `pitch`, `attack`, `decay`, `reverse`, `filter` and `gain`: see `sfx fields`.\n")
		s.WriteString("- `at` is in seconds from the impact. To land a sound on it, use minus its \"Loudest at\" time.\n")
		s.WriteString("- Mix two to four sounds with generated layers (noise, tone, grains), then check with `sfx inspect`.\n")
		fmt.Fprintf(&s, "- In music, a drum track plays a key: `\"drum\": %s, \"kit\": %s`.\n\n", first[len(kit)+1:], strconv.Quote(kit))
	}
	if melodic.Len() > 0 {
		fmt.Fprintf(&s, "In music, set `\"soundfont\": %s` and name an instrument in a track: `\"instrument\": \"...\"`.\n\n", strconv.Quote(base))
		fmt.Fprintf(&s, "## Instruments\n\nKey 60 is middle C (C4).\n\n| Name | Bank:program | Keys |\n|---|---|---|\n%s\n", melodic.String())
	}
	if len(all) > 0 {
		fmt.Fprintf(&s, "## Kits\n\n| Kit | Keys | Sounds |\n|---|---|---|\n%s\n", kits.String())
		s.WriteString("## Kit sounds\n\nTimes are in seconds. Tone is measured brightness, in Hz: deep, low, mid, bright or very bright.\nNames come from the original files.\n")
		last := ""
		for _, x := range all {
			if x.kit != last {
				fmt.Fprintf(&s, "\n### %s\n\n| Key | Sound | Length | Loudest at | Tone |\n|---|---|---|---|---|\n", x.kit)
				last = x.kit
			}
			s.WriteString(x.row)
		}
	}
	return replaceFile(out, []byte(s.String()))
}
