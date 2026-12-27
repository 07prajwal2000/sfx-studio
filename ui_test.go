package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUI(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "game")
	clean := func(p string) string { return strings.ReplaceAll(p, "\\", "/") }
	r := preset(t, "claw")
	r.Seed = 9007199254740993 // more digits than a JavaScript number holds
	if err := writeJSON(filepath.Join(dir, "style.json"), defaultStyle); err != nil {
		t.Fatal(err)
	}
	r.Style = "style.json"
	file := filepath.Join(dir, "claw.json")
	for _, p := range []string{file, filepath.Join(base, "outside.json")} {
		if err := writeJSON(p, r); err != nil {
			t.Fatal(err)
		}
	}
	u, err := newUI(dir, "127.0.0.1:5000")
	if err != nil {
		t.Fatal(err)
	}
	defer u.root.Close()

	send := func(path string, body map[string]any, change func(*http.Request)) (int, map[string]any) {
		b, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "http://127.0.0.1:5000"+path, strings.NewReader(string(b)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Token", u.token)
		req.Header.Set("Origin", "http://127.0.0.1:5000")
		if change != nil {
			change(req)
		}
		w := httptest.NewRecorder()
		u.ServeHTTP(w, req)
		var out map[string]any
		json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	for name, change := range map[string]func(*http.Request){
		"host":    func(r *http.Request) { r.Host = "evil.example:5000" },
		"port":    func(r *http.Request) { r.Host = "127.0.0.1:80" },
		"origin":  func(r *http.Request) { r.Header.Set("Origin", "http://evil.example") },
		"null":    func(r *http.Request) { r.Header.Set("Origin", "null") },
		"token":   func(r *http.Request) { r.Header.Del("X-Token") },
		"content": func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") },
		"method":  func(r *http.Request) { r.Method = "GET" },
	} {
		if code, _ := send("/api/list", nil, change); code != 403 {
			t.Errorf("bad %s: got %d, want 403", name, code)
		}
	}
	req := httptest.NewRequest("GET", "http://evil.example:5000/", nil)
	w := httptest.NewRecorder()
	if u.ServeHTTP(w, req); w.Code != 403 || strings.Contains(w.Body.String(), u.token) {
		t.Error("the page, with its token, was given to another host name")
	}

	_, list := send("/api/list", nil, nil)
	if n := len(list["items"].([]any)); n != 1 {
		t.Errorf("listed %d recipes, want 1 without style.json: %v", n, list["items"])
	}

	code, got := send("/api/load", map[string]any{"path": "claw.json"}, nil)
	if code != 200 {
		t.Fatal(got)
	}
	doc := json.RawMessage(got["doc"].(string))
	paths := []string{"../outside.json", "sub/../../outside.json", `..\outside.json`, clean(base) + "/outside.json", "/outside.json", "claw.json:x.json", ""}
	if os.Symlink(base, filepath.Join(dir, "link")) == nil { // needs developer mode on Windows
		paths = append(paths, "link/outside.json", "link/new.json")
	}
	for _, p := range paths {
		if code, _ := send("/api/load", map[string]any{"path": p}, nil); code == 200 {
			t.Errorf("load accepted %q", p)
		}
		if p == "" {
			continue // means the recipe's own file
		}
		if code, _ := send("/api/save", map[string]any{"path": "claw.json", "to": p, "doc": doc, "overwrite": true}, nil); code == 200 {
			t.Errorf("save accepted %q", p)
		}
		if code, _ := send("/api/export", map[string]any{"path": "claw.json", "to": strings.TrimSuffix(p, ".json") + ".wav", "takes": 1, "doc": doc, "overwrite": true}, nil); code == 200 {
			t.Errorf("export accepted %q", p)
		}
	}

	// Saving without changes gives the same file; an edit gives what "sfx set" would.
	before, _ := os.ReadFile(file)
	save := map[string]any{"path": "claw.json", "doc": doc, "hash": got["hash"]}
	if code, out := send("/api/save", save, nil); code != 200 {
		t.Fatal(out)
	}
	if after, _ := os.ReadFile(file); string(after) != string(before) {
		t.Error("saving without an edit changed the file")
	}
	save["doc"] = json.RawMessage(strings.Replace(string(doc), `"weight":0.5`, `"weight":0.7`, 1))
	_, out := send("/api/save", save, nil)
	if back, err := loadRecipe(file); err != nil || back.Weight != 0.7 || back.Seed != r.Seed {
		t.Errorf("edit not saved: %v %v %v", back, err, out)
	}

	// The hash is now old, as if an agent had edited the file.
	if code, out := send("/api/save", save, nil); code != 409 || out["conflict"] != true {
		t.Errorf("changed on disk: got %d %v", code, out)
	}
	save["overwrite"] = true
	if code, _ := send("/api/save", save, nil); code != 200 {
		t.Error("confirmed overwrite refused")
	}
	delete(save, "overwrite")
	save["to"] = "sub/other.json"
	if code, _ := send("/api/save", save, nil); code != 200 {
		t.Error("save as failed")
	}
	if c, err := loadRecipe(filepath.Join(dir, "sub", "other.json")); err != nil || c.Style != "../style.json" {
		t.Errorf("style link not kept: %v", err)
	}
	if code, out := send("/api/save", save, nil); code != 409 || out["exists"] != true {
		t.Errorf("save as over another file: got %d %v", code, out)
	}
	save["to"], save["overwrite"] = "style.json", true
	if code, _ := send("/api/save", save, nil); code == 200 {
		t.Error("a recipe replaced style.json")
	}
}

func TestUIGrid(t *testing.T) {
	m := battle(t)
	m.Order = []string{"a"}
	m.Sections = map[string]Section{"a": {Bars: 2, Chords: "Dm A7", From: 1, To: 1}}
	m.Tracks = map[string]Track{"x": {Instrument: "0", Low: "D3", Volume: 1, Stem: "s", Parts: map[string]string{"a": "1,5! - | c 1_"}}}
	b, _ := json.Marshal(m)
	u, err := newUI(t.TempDir(), "127.0.0.1:5000")
	if err != nil {
		t.Fatal(err)
	}
	defer u.root.Close()
	out, err := u.grid(nil, &uiReq{Path: "m.json", Doc: b, Track: "x", Section: "a"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ = json.Marshal(out.(map[string]any)["chords"])
	for _, want := range []string{`"5!":[57]`, `"c":[57,61,52,55]`, `"1_":[45]`, `"62":"8"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("grid lacks %s: %s", want, b)
		}
	}
}
