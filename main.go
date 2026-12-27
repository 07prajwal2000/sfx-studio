// sfx makes game sounds from small, editable recipes.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const usage = `sfx: game sounds from editable JSON recipes

  sfx init                          write style.json, the look-and-feel shared by one game's sounds
  sfx new <action> [-o hit.json]    start a recipe: %s
      --material M --weight 0-1 --force 0-1 --seed N --style style.json --force-overwrite
  sfx set <recipe> path=value...    edit in place, e.g. material=stone layers.thump.decay=0.3
      -o other.json                 save as another file instead
      layers.NAME=null deletes a layer; setting layers.NAME.source creates one
  sfx render <recipe> [-o x.wav]    make a WAV
  sfx export <recipe> [-o x.ogg]    make an OGG (or .mp3, .wav)
      --takes N                     N variations: x-01.ogg, x-02.ogg, ...
      --mono                        one channel, for sounds the game positions itself
      --stems                       music: also one synced file per stem, for combat fades
      --loops N                     music: repeat N times, to hear the loop point
  sfx instruments                   every instrument in the SoundFont, for music tracks
      --soundfont my.sf2            look in another font
      -o my-README.md               write a guide to it: every kit sound, its length and tone
  sfx font <font.json> [-o my.sf2]  build a small SoundFont from other fonts, recordings and recipes
  sfx inspect <recipe|audio>        loudness, clipping, attack, brightness
      --png x.png --take N          also draw a spectrogram; pick the variation
  sfx import <audio>                copy a recording into samples/ for "sample" layers
      --source URL --author NAME --license CC0 --dir samples
  sfx ui [folder]                   edit the recipes in a folder on a local web page
      --port N --no-open            fixed port; do not open the browser
  sfx fields                        every recipe field, its range and meaning

Music patterns: bars split by |, equal steps by spaces. . rest, - hold, 1-15 scale degree
above the chord root, c chord, D4 exact note, x hit; ^ _ octave, ! accent, ? ghost, 1,5 stack.

Every command accepts --json. Materials: %s
`

func main() {
	asJSON := false
	for _, a := range os.Args[1:] {
		asJSON = asJSON || a == "--json" || a == "-json"
	}
	out, text, err := run(os.Args[1:])
	if err != nil {
		if asJSON {
			json.NewEncoder(os.Stdout).Encode(map[string]string{"error": err.Error()})
		} else {
			fmt.Fprintln(os.Stderr, "error:", err)
		}
		os.Exit(1)
	}
	if asJSON {
		json.NewEncoder(os.Stdout).Encode(out)
	} else {
		fmt.Println(strings.TrimRight(text, "\n"))
	}
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// run returns the machine-readable result and its human text.
func run(args []string) (any, string, error) {
	help := fmt.Sprintf(usage, strings.Join(actions(), ", "), strings.Join(materialNames(), ", "))
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		return map[string]string{"help": help}, help, nil
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(new(strings.Builder))
	fs.Bool("json", false, "")
	o := fs.String("o", "", "")
	mat := fs.String("material", "", "")
	weight := fs.Float64("weight", -1, "")
	force := fs.Float64("force", -1, "")
	seed := fs.Int64("seed", 1, "")
	style := fs.String("style", "", "")
	over := fs.Bool("force-overwrite", false, "")
	takes := fs.Int("takes", 1, "")
	take := fs.Int("take", 1, "")
	mono := fs.Bool("mono", false, "")
	png := fs.String("png", "", "")
	source := fs.String("source", "", "")
	license := fs.String("license", "", "")
	font := fs.String("soundfont", "GeneralUser-GS.sf2", "")
	loops := fs.Int("loops", 1, "")
	stems := fs.Bool("stems", false, "")
	author := fs.String("author", "", "")
	dir := fs.String("dir", "samples", "")
	port := fs.Int("port", 0, "")
	noOpen := fs.Bool("no-open", false, "")
	var pos []string
	for rest := args[1:]; ; { // allow flags after file names
		if err := fs.Parse(rest); err != nil {
			return nil, "", fmt.Errorf("%w (see: sfx help)", err)
		}
		if fs.NArg() == 0 {
			break
		}
		pos = append(pos, fs.Arg(0))
		rest = fs.Args()[1:]
	}
	need := func(n int, what string) error {
		if len(pos) < n {
			return fmt.Errorf("sfx %s needs %s (see: sfx help)", args[0], what)
		}
		return nil
	}
	guard := func(p string) error {
		if exists(p) && !*over {
			return fmt.Errorf("%s already exists; pick another name or add --force-overwrite", p)
		}
		return nil
	}

	switch args[0] {
	case "init":
		if err := guard("style.json"); err != nil {
			return nil, "", err
		}
		return map[string]string{"style": "style.json"}, "wrote style.json", writeJSON("style.json", defaultStyle)

	case "new":
		if err := need(1, "an action: "+strings.Join(actions(), ", ")); err != nil {
			return nil, "", err
		}
		b, err := presetFS.ReadFile("presets/" + pos[0] + ".json")
		if err != nil {
			return nil, "", fmt.Errorf("unknown action %q, choose from: %s", pos[0], strings.Join(actions(), ", "))
		}
		d, err := parseDoc(b, ".")
		if err != nil {
			return nil, "", err
		}
		p := *o
		if p == "" {
			p = pos[0] + ".json"
		}
		if err := guard(p); err != nil {
			return nil, "", err
		}
		if *style == "" && exists("style.json") {
			*style = "style.json"
		}
		if m, ok := d.(*Music); ok {
			if *mat != "" || *weight >= 0 || *force >= 0 {
				return nil, "", errors.New("music has no material, weight or force; edit its tempo, sections and tracks with sfx set")
			}
			m.Seed, m.Style = *seed, *style
			if m.style, err = loadStyle(".", m.Style); err != nil {
				return nil, "", err
			}
			return map[string]any{"recipe": p, "tracks": keysOf(m.Tracks), "seconds": m.seconds()},
				fmt.Sprintf("wrote %s (%.1f s, tracks: %s)", p, m.seconds(), strings.Join(keysOf(m.Tracks), ", ")), m.save(p)
		}
		r := d.(*Recipe)
		r.Seed = *seed
		if *mat != "" {
			r.Material = *mat
		}
		set := map[string]bool{}
		fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
		if set["weight"] {
			r.Weight = *weight
		}
		if set["force"] {
			r.Force = *force
		}
		r.Style = *style
		if r, err = r.edit(nil); err != nil { // revalidate, and load the style
			return nil, "", err
		}
		return map[string]any{"recipe": p, "layers": r.layerNames()}, fmt.Sprintf("wrote %s (layers: %s)", p, strings.Join(r.layerNames(), ", ")), r.save(p)

	case "set":
		if err := need(2, "a recipe and at least one path=value"); err != nil {
			return nil, "", err
		}
		r, err := loadDoc(pos[0])
		if err != nil {
			return nil, "", err
		}
		b, err := edit(r, pos[1:])
		if err == nil {
			r, err = parseDoc(b, filepath.Dir(pos[0]))
		}
		if err != nil {
			return nil, "", fmt.Errorf("nothing saved: %w", err)
		}
		p := pos[0]
		if *o != "" {
			p = *o
			if err := guard(p); err != nil {
				return nil, "", err
			}
		}
		return map[string]string{"recipe": p}, "saved " + p, r.save(p)

	case "render", "export":
		if err := need(1, "a recipe"); err != nil {
			return nil, "", err
		}
		if *takes < 1 || *takes > 99 {
			return nil, "", errors.New("--takes must be 1 to 99")
		}
		if *loops < 1 || *loops > 10 {
			return nil, "", errors.New("--loops must be 1 to 10")
		}
		r, err := loadDoc(pos[0])
		if err != nil {
			return nil, "", err
		}
		music, isMusic := r.(*Music)
		if (*stems || *loops > 1) && !isMusic {
			return nil, "", errors.New("--stems and --loops are for music")
		}
		p := *o
		if p == "" {
			ext := map[string]string{"render": ".wav", "export": ".ogg"}[args[0]]
			p = strings.TrimSuffix(pos[0], filepath.Ext(pos[0])) + ext
		}
		var files []string
		for t := 1; t <= *takes; t++ {
			f := p
			if *takes > 1 {
				ext := filepath.Ext(p)
				f = fmt.Sprintf("%s-%02d%s", strings.TrimSuffix(p, ext), t, ext)
			}
			var a *Audio
			parts := map[string]*Audio{}
			if isMusic {
				a, parts, err = music.mixdown(t)
			} else {
				a, err = r.render(t)
			}
			if err != nil {
				return nil, "", err
			}
			one := *a
			for range *loops - 1 {
				mixInto(a, &one, len(a.L), 1)
			}
			if err := a.write(f, *mono); err != nil {
				return nil, "", err
			}
			files = append(files, f)
			if *stems {
				ext := filepath.Ext(f)
				for _, s := range keysOf(parts) {
					sf := strings.TrimSuffix(f, ext) + "." + s + ext
					if err := parts[s].write(sf, *mono); err != nil {
						return nil, "", err
					}
					files = append(files, sf)
				}
			}
		}
		text, warn := "wrote "+strings.Join(files, ", "), ""
		if isMusic && music.Loop && strings.EqualFold(filepath.Ext(p), ".mp3") {
			warn = "MP3 adds a short gap at the loop point; use .ogg for looping music"
			text += "\nwarning: " + warn
		}
		return map[string]any{"files": files, "warning": warn}, text, nil

	case "inspect":
		if err := need(1, "a recipe or audio file"); err != nil {
			return nil, "", err
		}
		var a *Audio
		impact := -1.0
		var seam *Seam
		if strings.EqualFold(filepath.Ext(pos[0]), ".json") {
			r, err := loadDoc(pos[0])
			if err != nil {
				return nil, "", err
			}
			if a, err = r.render(max(1, *take)); err != nil {
				return nil, "", err
			}
			switch r := r.(type) {
			case *Recipe:
				impact = r.Impact
			case *Music:
				if r.Loop {
					seam = a.seam(float64(r.Beats) * 60 / r.Tempo * SR)
				}
			}
		} else {
			var err error
			if a, err = decode(pos[0]); err != nil {
				return nil, "", err
			}
		}
		rep, frames := analyse(a)
		rep.Seam = seam
		if impact >= 0 {
			rep.Impact = &impact
		}
		if *png != "" {
			if err := spectrogram(*png, frames, impact); err != nil {
				return nil, "", err
			}
			rep.Image = *png
		}
		b, err := json.MarshalIndent(rep, "", "  ")
		return rep, string(b), err

	case "import":
		if err := need(1, "an audio file"); err != nil {
			return nil, "", err
		}
		if _, err := os.Stat(pos[0]); err != nil {
			return nil, "", err
		}
		base := strings.TrimSuffix(filepath.Base(pos[0]), filepath.Ext(pos[0])) + ".wav"
		p := filepath.Join(*dir, base)
		if err := guard(p); err != nil {
			return nil, "", err
		}
		// Read the credits first: a broken file must stop us before anything is written.
		creditsPath := filepath.Join(*dir, "credits.json")
		credits := map[string]map[string]string{}
		if b, err := os.ReadFile(creditsPath); err == nil {
			if err := json.Unmarshal(b, &credits); err != nil {
				return nil, "", fmt.Errorf("%s: %w", creditsPath, err)
			}
		} else if !os.IsNotExist(err) {
			return nil, "", err
		}
		a, err := decode(pos[0])
		if err != nil {
			return nil, "", err
		}
		if err := a.write(p, true); err != nil {
			return nil, "", err
		}
		lic, warn := *license, ""
		if lic == "" {
			lic = "unknown"
			warn = "licence not recorded; add --license before shipping this sound"
		} else if strings.Contains(strings.ToUpper(lic), "NC") {
			warn = lic + " does not allow use in a game you sell"
		}
		credits[base] = map[string]string{"original": filepath.Base(pos[0]), "source": *source, "author": *author, "license": lic}
		if err := writeJSON(creditsPath, credits); err != nil {
			return nil, "", err
		}
		text := "wrote " + p
		if warn != "" {
			text += "\nwarning: " + warn
		}
		return map[string]string{"sample": filepath.ToSlash(p), "warning": warn}, text, nil

	case "font":
		if err := need(1, "a font recipe"); err != nil {
			return nil, "", err
		}
		f, err := loadFont(pos[0])
		if err != nil {
			return nil, "", err
		}
		p := *o
		if p == "" {
			p = strings.TrimSuffix(pos[0], filepath.Ext(pos[0])) + ".sf2"
		}
		b, err := f.build()
		if err != nil {
			return nil, "", fmt.Errorf("%s: %w", pos[0], err)
		}
		sum, err := f.writeFont(b, p, *over)
		if err != nil {
			return nil, "", err
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, "", err
		}
		if err := writeFontDoc(abs, readmePath(p), f.labels()); err != nil {
			return nil, "", err
		}
		var s strings.Builder
		fmt.Fprintf(&s, "wrote %s (%.1f MB), %s and %s\n", p, float64(len(b.data))/1e6, readmePath(p), licensePath(p))
		for _, x := range b.slots {
			fmt.Fprintf(&s, "%d:%d %s\n", x.Bank, x.Program, x.Name)
		}
		for _, w := range b.warn {
			fmt.Fprintln(&s, "warning:", w)
		}
		return map[string]any{"soundfont": p, "readme": readmePath(p), "licenses": licensePath(p), "bytes": len(b.data), "sha256": sum,
			"instruments": b.slots, "warnings": append([]string{}, b.warn...)}, s.String(), nil

	case "instruments":
		sf, _, err := (&Music{SoundFont: *font, dir: "."}).font()
		if err != nil {
			return nil, "", err
		}
		var names []string
		var s strings.Builder
		for _, p := range sf.Presets {
			names = append(names, p.Name)
			fmt.Fprintf(&s, "%d:%d %s\n", p.BankNumber, p.PatchNumber, p.Name)
		}
		if *o != "" {
			if err := writeFontDoc(*font, *o, nil); err != nil {
				return nil, "", err
			}
			return map[string]any{"instruments": names, "readme": *o}, "wrote " + *o, nil
		}
		return map[string]any{"instruments": names}, s.String(), nil

	case "ui":
		return nil, "", serveUI(append(pos, ".")[0], *port, !*noOpen, fs.Lookup("json").Value.String() == "true")

	case "fields":
		type doc struct {
			Field string  `json:"field"`
			Min   float64 `json:"min"`
			Max   float64 `json:"max"`
			Doc   string  `json:"doc"`
		}
		var docs []doc
		var s strings.Builder
		add := func(prefix string, fs []field) {
			for _, f := range fs {
				docs = append(docs, doc{prefix + f.name, f.lo, f.hi, f.doc})
				fmt.Fprintf(&s, "%-26s %g to %g: %s\n", prefix+f.name, f.lo, f.hi, f.doc)
			}
		}
		add("", (&Recipe{}).fields())
		add("layers.*.", (&Layer{}).fields())
		add("(music) ", (&Music{}).fields())
		add("(music) tracks.*.", (&Track{}).fields())
		add("(font) ", (&FontSound{}).fields())
		opts := map[string]any{
			"material": materialNames(), "layers.*.source": choices["source"], "layers.*.wave": choices["wave"][1:],
			"layers.*.filter": choices["filter"][1:], "layers.*.sweep": choices["sweep"][1:],
			"layers.*.material": append([]string{"auto"}, materialNames()...),
			"layers.*.tuned":    "true snaps freq to the style's key", "layers.*.reverse": "true plays a sample backwards",
			"layers.*.file":        "sample path, relative to the recipe; or font.sf2#Kit:40, or font.sf2#Kit:40-45 to give each take another sound",
			"(music) tracks.*.kit": "drum kit name or program, for drum tracks; default 0",
		}
		for _, k := range []string{"material", "layers.*.source", "layers.*.wave", "layers.*.filter", "layers.*.sweep", "layers.*.material", "layers.*.tuned", "layers.*.reverse", "layers.*.file", "(music) tracks.*.kit"} {
			fmt.Fprintf(&s, "%-26s %v\n", k, opts[k])
		}
		return map[string]any{"numbers": docs, "options": opts}, s.String(), nil
	}
	return nil, "", fmt.Errorf("unknown command %q (see: sfx help)", args[0])
}
