package main

import (
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed ui.html
var uiHTML string

// ui serves the editor page. The page holds the recipe being edited; the server parses,
// renders and saves it with the same code as the command line.
type ui struct {
	dir   string   // absolute folder; no path from the page may leave it
	root  *os.Root // the same folder, to catch links that lead out of it
	host  string   // 127.0.0.1:port
	token string   // proves a request comes from our page
	files sync.Mutex
	music sync.Mutex // one music render at a time: each needs a lot of memory
}

func newUI(folder, host string) (*ui, error) {
	dir, err := filepath.Abs(folder)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &ui{dir: dir, root: root, host: host, token: rand.Text()}, nil
}

func serveUI(folder string, port int, open, asJSON bool) error {
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	u, err := newUI(folder, l.Addr().String())
	if err != nil {
		return err
	}
	link := "http://" + u.host + "/"
	if asJSON {
		json.NewEncoder(os.Stdout).Encode(map[string]string{"url": link, "folder": u.dir})
	} else {
		fmt.Printf("editing %s at %s (Ctrl+C stops)\n", u.dir, link)
	}
	if open {
		cmd := map[string][]string{"windows": {"rundll32", "url.dll,FileProtocolHandler"}, "darwin": {"open"}}[runtime.GOOS]
		if cmd == nil {
			cmd = []string{"xdg-open"}
		}
		if err := exec.Command(cmd[0], append(cmd[1:], link)...).Start(); err != nil {
			fmt.Fprintln(os.Stderr, "could not open a browser, open the address yourself:", err)
		}
	}
	return (&http.Server{Handler: u, ReadHeaderTimeout: 10 * time.Second}).Serve(l)
}

// uiReq is the body of every call from the page.
type uiReq struct {
	Path      string          `json:"path"` // the recipe, relative to the folder
	To        string          `json:"to"`   // save as, export
	Doc       json.RawMessage `json:"doc"`  // the recipe as edited
	Hash      string          `json:"hash"` // of the file when the page loaded it
	Overwrite bool            `json:"overwrite"`
	Take      int             `json:"take"`
	Takes     int             `json:"takes"`
	Mono      bool            `json:"mono"`
	Skip      []string        `json:"skip"` // muted layers or tracks
	Track     string          `json:"track"`
	Section   string          `json:"section"`
}

// uiError carries what the page needs to offer a choice.
type uiError struct {
	Msg      string `json:"error"`
	Conflict bool   `json:"conflict,omitempty"` // changed on disk
	Exists   bool   `json:"exists,omitempty"`   // would replace another file
}

func (e uiError) Error() string { return e.Msg }

func (u *ui) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fail := func(code int, e uiError) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(e)
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	// Another website can reach this port: by its own name (DNS rebinding) or as a cross-site request.
	_, port, _ := net.SplitHostPort(u.host)
	if r.Host != u.host && r.Host != "localhost:"+port {
		fail(http.StatusForbidden, uiError{Msg: "wrong host"})
		return
	}
	if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
		fail(http.StatusForbidden, uiError{Msg: "wrong origin"})
		return
	}
	if r.URL.Path == "/" && r.Method == http.MethodGet {
		nonce := rand.Text()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", fmt.Sprintf("default-src 'none'; script-src 'nonce-%s'; style-src 'nonce-%s'; connect-src 'self'; img-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'", nonce, nonce))
		fmt.Fprint(w, strings.NewReplacer("{{NONCE}}", nonce, "{{TOKEN}}", u.token).Replace(uiHTML))
		return
	}
	call := map[string]func(http.ResponseWriter, *uiReq) (any, error){
		"/api/list": u.list, "/api/load": u.load, "/api/render": u.render, "/api/grid": u.grid, "/api/save": u.save, "/api/export": u.export,
	}[r.URL.Path]
	if call == nil {
		fail(http.StatusNotFound, uiError{Msg: "no such page"})
		return
	}
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if r.Method != http.MethodPost || ct != "application/json" || r.Header.Get("X-Token") != u.token {
		fail(http.StatusForbidden, uiError{Msg: "this page belongs to an earlier run of sfx ui; reload it"})
		return
	}
	var q uiReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&q); err != nil {
		fail(http.StatusBadRequest, uiError{Msg: err.Error()})
		return
	}
	out, err := call(w, &q)
	var f uiError
	switch {
	case errors.As(err, &f):
		fail(http.StatusConflict, f)
	case err != nil:
		fail(http.StatusUnprocessableEntity, uiError{Msg: err.Error()})
	case out != nil:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	}
}

// inside turns a path from the page into a real one, refusing anything outside the folder.
func (u *ui) inside(p string) (string, error) {
	p = filepath.FromSlash(strings.TrimSpace(p))
	if !filepath.IsLocal(p) || p == "." {
		return "", fmt.Errorf("%s must be a file inside the open folder", filepath.ToSlash(p))
	}
	for q := p; q != "."; q = filepath.Dir(q) { // the nearest part that exists must not be a link leading out
		if _, err := u.root.Stat(q); err == nil {
			break
		} else if _, lerr := u.root.Lstat(q); lerr == nil || !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("%s must be a file inside the open folder: %w", filepath.ToSlash(p), err)
		}
	}
	return filepath.Join(u.dir, p), nil
}

func (u *ui) recipePath(p string) (string, error) {
	f, err := u.inside(p)
	if err == nil && !strings.EqualFold(filepath.Ext(f), ".json") {
		err = fmt.Errorf("%q must end in .json", p)
	}
	return f, err
}

// doc parses the recipe in a request, with links relative to the file it came from.
func (u *ui) doc(q *uiReq) (Doc, error) {
	p, err := u.recipePath(q.Path)
	if err != nil {
		return nil, err
	}
	return parseDoc(q.Doc, filepath.Dir(p))
}

// kindOf tells recipes from other JSON files, such as style.json: "" is not a recipe.
func kindOf(b []byte) string {
	var k struct {
		Kind   string
		Layers json.RawMessage
	}
	var syntax *json.SyntaxError
	switch err := json.Unmarshal(b, &k); {
	case errors.As(err, &syntax):
		return "broken" // listed, so that opening it says what is wrong
	case err != nil:
		return ""
	case k.Kind == "music":
		return "music"
	case k.Layers != nil:
		return "sfx"
	}
	return ""
}

func hashOf(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func (u *ui) list(http.ResponseWriter, *uiReq) (any, error) {
	type item struct {
		Path string `json:"path"`
		Kind string `json:"kind"`
	}
	items := []item{}
	err := fs.WalkDir(u.root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == "." {
				return err
			}
			return nil // one unreadable folder must not hide the rest
		}
		if d.IsDir() {
			if p != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(filepath.Ext(p), ".json") {
			return nil
		}
		if st, err := d.Info(); err != nil || st.Size() > 4<<20 {
			return nil
		}
		if b, err := u.root.ReadFile(filepath.FromSlash(p)); err == nil {
			if k := kindOf(b); k != "" {
				items = append(items, item{p, k})
			}
		}
		return nil
	})
	type num struct {
		Name string  `json:"name"`
		Lo   float64 `json:"lo"`
		Hi   float64 `json:"hi"`
		Doc  string  `json:"doc"`
	}
	nums := func(fs []field) (out []num) {
		for _, f := range fs {
			out = append(out, num{f.name, f.lo, f.hi, f.doc})
		}
		return
	}
	return map[string]any{
		"folder": u.dir, "items": items, "choices": choices, "materials": materialNames(),
		"fields": map[string]any{"recipe": nums((&Recipe{}).fields()), "layer": nums((&Layer{}).fields()), "music": nums((&Music{}).fields()), "track": nums((&Track{}).fields())},
	}, err
}

func (u *ui) load(_ http.ResponseWriter, q *uiReq) (any, error) {
	p, err := u.recipePath(q.Path)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	return u.loaded(q.Path, p, b)
}

func (u *ui) loaded(rel, p string, b []byte) (any, error) {
	d, err := parseDoc(b, filepath.Dir(p))
	if err != nil {
		return nil, err
	}
	kind := "sfx"
	if _, ok := d.(*Music); ok {
		kind = "music"
	}
	// doc has the defaults filled in. It is sent as text: the page must keep 64-bit seeds exact.
	text, err := json.Marshal(d)
	return map[string]any{"path": filepath.ToSlash(rel), "kind": kind, "doc": string(text), "hash": hashOf(b)}, err
}

type uiBar struct {
	Name  string  `json:"name"`
	Start float64 `json:"start"` // seconds into the file, for this take
	Len   float64 `json:"len"`
}

// render sends a WAV. Muted layers and tracks are left out of the sound only.
func (u *ui) render(w http.ResponseWriter, q *uiReq) (any, error) {
	d, err := u.doc(q)
	if err != nil {
		return nil, err
	}
	take := max(1, q.Take)
	bars := []uiBar{}
	switch d := d.(type) {
	case *Recipe:
		names := d.layerNames()
		bars = make([]uiBar, len(names))
		errs := make([]error, len(names))
		var wg sync.WaitGroup
		for i, n := range names { // the engine knows best how long a layer lasts
			wg.Go(func() {
				x, at, err := d.renderLayer(n, d.Layers[n], take)
				if err != nil {
					errs[i] = fmt.Errorf("layers.%s: %w", n, err)
				}
				bars[i] = uiBar{n, float64(at) / SR, float64(len(x)) / SR}
			})
		}
		wg.Wait()
		if err := errors.Join(errs...); err != nil {
			return nil, err
		}
		for _, n := range q.Skip {
			delete(d.Layers, n)
		}
		if len(d.Layers) == 0 {
			return nil, errors.New("every layer is muted")
		}
	case *Music:
		u.music.Lock()
		defer u.music.Unlock()
		for _, n := range q.Skip {
			delete(d.Tracks, n)
		}
		if len(d.Tracks) == 0 {
			return nil, errors.New("every track is muted")
		}
	}
	a, err := d.render(take)
	if err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp("", "sfx-ui-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	f := filepath.Join(tmp, "take.wav")
	if err := a.write(f, false); err != nil {
		return nil, err
	}
	b, err := os.ReadFile(f)
	if err != nil {
		return nil, err
	}
	info, _ := json.Marshal(bars)
	w.Header().Set("X-Bars", url.PathEscape(string(info)))
	w.Header().Set("Content-Type", "audio/wav")
	w.Write(b)
	return nil, nil
}

// grid checks the music and tells the page which notes one track's steps play in one section,
// by asking the engine about each step on its own.
func (u *ui) grid(_ http.ResponseWriter, q *uiReq) (any, error) {
	d, err := u.doc(q)
	if err != nil {
		return nil, err
	}
	m, ok := d.(*Music)
	if !ok {
		return nil, errors.New("only music has a note grid")
	}
	t, ok := m.Tracks[q.Track]
	s, ok2 := m.Sections[q.Section]
	if !ok || !ok2 {
		return nil, errors.New("no such track or section")
	}
	type notes struct {
		Keys map[string][]int `json:"keys"` // what each part of a step plays
		Add  map[int]string   `json:"add"`  // how to write a pitch so that it follows the chord
	}
	low := 48
	if t.Low != "" {
		low, _ = noteNumber(t.Low) // parseDoc has checked it
	}
	byChord := map[string]notes{}
	var bars []string
	chords := strings.Fields(s.Chords)
	for b := range s.Bars {
		c := chords[b%len(chords)]
		bars = append(bars, c)
		if _, done := byChord[c]; done {
			continue
		}
		probe := func(part string) (keys []int) {
			one, pt := *m, t
			pt.Parts = map[string]string{"s": part}
			one.Order, one.Sections, one.Tracks = []string{"s"}, map[string]Section{"s": {1, c, 1, 1}}, map[string]Track{q.Track: pt}
			ns, _ := one.notes(q.Track, 1) // an unplayable step has no notes
			for _, n := range ns {
				keys = append(keys, n.key)
			}
			return
		}
		g := notes{map[string][]int{}, map[int]string{}}
		for _, part := range strings.FieldsFunc(t.Parts[q.Section], func(r rune) bool { return strings.ContainsRune(" \t\r\n|,", r) }) {
			if part != "." && part != "-" && g.Keys[part] == nil {
				g.Keys[part] = probe(part)
			}
		}
		if t.Instrument != "" {
			for i := 1; i <= 22; i++ {
				tok := fmt.Sprint(i)
				if i > 15 {
					tok = fmt.Sprint(i-15) + "_"
				}
				if k := probe(tok); len(k) == 1 && g.Add[k[0]] == "" {
					g.Add[k[0]] = tok
				}
			}
		}
		byChord[c] = g
	}
	return map[string]any{"bars": bars, "chords": byChord, "low": low, "drum": t.Instrument == "", "key": t.Drum, "seconds": m.seconds()}, nil
}

func sameFile(a, b string) bool {
	x, err := os.Stat(a)
	y, err2 := os.Stat(b)
	return err == nil && err2 == nil && os.SameFile(x, y)
}

func (u *ui) save(_ http.ResponseWriter, q *uiReq) (any, error) {
	d, err := u.doc(q)
	if err != nil {
		return nil, fmt.Errorf("nothing saved: %w", err)
	}
	from, _ := u.recipePath(q.Path)
	if q.To == "" {
		q.To = q.Path
	}
	to, err := u.recipePath(q.To)
	if err != nil {
		return nil, err
	}
	u.files.Lock()
	defer u.files.Unlock()
	old, err := os.ReadFile(to)
	switch {
	case err != nil && !os.IsNotExist(err):
		return nil, err
	case from == to || sameFile(from, to):
		// ponytail: a CLI write in the instant between this check and the rename is lost; use file locks if it matters
		if !q.Overwrite && (err != nil || hashOf(old) != q.Hash) {
			return nil, uiError{Msg: q.To + " changed on disk since you opened it", Conflict: true}
		}
	case err == nil && kindOf(old) == "":
		return nil, fmt.Errorf("%s is not a recipe, so it will not be replaced; pick another name", q.To)
	case err == nil && !q.Overwrite:
		return nil, uiError{Msg: q.To + " already exists", Exists: true}
	}
	if err := d.save(to); err != nil {
		return nil, err
	}
	b, err := os.ReadFile(to)
	if err != nil {
		return nil, err
	}
	return u.loaded(q.To, to, b)
}

func (u *ui) export(_ http.ResponseWriter, q *uiReq) (any, error) {
	d, err := u.doc(q)
	if err != nil {
		return nil, err
	}
	if q.Takes < 1 || q.Takes > 99 {
		return nil, errors.New("takes must be 1 to 99")
	}
	p, err := u.inside(q.To)
	if err != nil {
		return nil, err
	}
	ext := filepath.Ext(p)
	if _, ok := formats[strings.ToLower(ext)]; !ok {
		return nil, errors.New("the file name must end in .ogg, .mp3 or .wav")
	}
	var files, taken []string
	for t := 1; t <= q.Takes; t++ {
		rel := q.To
		if q.Takes > 1 { // the names sfx export uses
			rel = fmt.Sprintf("%s-%02d%s", strings.TrimSuffix(q.To, ext), t, ext)
		}
		f, err := u.inside(rel)
		if err != nil {
			return nil, err
		}
		if exists(f) {
			taken = append(taken, rel)
		}
		files = append(files, rel)
	}
	if len(taken) > 0 && !q.Overwrite {
		return nil, uiError{Msg: strings.Join(taken, ", ") + " already there", Exists: true}
	}
	if _, ok := d.(*Music); ok {
		u.music.Lock()
		defer u.music.Unlock()
	}
	for i, rel := range files {
		a, err := d.render(i + 1)
		if err != nil {
			return nil, err
		}
		f, err := u.inside(rel)
		if err != nil {
			return nil, err
		}
		if err := a.write(f, q.Mono); err != nil {
			return nil, err
		}
	}
	return map[string]any{"files": files}, nil
}
