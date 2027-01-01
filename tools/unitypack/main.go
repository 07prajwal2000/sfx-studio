// Command unitypack extracts a .unitypackage without Unity.
//
// A package is a gzipped tar with one directory per asset, holding "asset"
// (the file) and "pathname" (where it lived in the Unity project).
package main

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// unpack writes the assets in src under out and returns how many it wrote.
func unpack(src, out string) (int, error) {
	f, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", src, err)
	}

	if err := os.MkdirAll(out, 0o755); err != nil {
		return 0, err
	}
	// An asset can come before its pathname, so stage it until both are read.
	tmp, err := os.MkdirTemp(out, ".unpack-*")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmp)

	assets := map[string]string{} // asset directory -> staged file
	names := map[string]string{}  // asset directory -> project path
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, fmt.Errorf("%s: %w", src, err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		dir, kind := path.Split(path.Clean(h.Name))
		switch kind {
		case "asset":
			staged := filepath.Join(tmp, strconv.Itoa(len(assets)))
			w, err := os.Create(staged)
			if err != nil {
				return 0, err
			}
			_, err = io.Copy(w, tr)
			if err := errors.Join(err, w.Close()); err != nil {
				return 0, err
			}
			assets[dir] = staged
		case "pathname":
			b, err := io.ReadAll(tr)
			if err != nil {
				return 0, err
			}
			line, _, _ := strings.Cut(string(b), "\n")
			names[dir] = strings.TrimSpace(line)
		}
	}

	n := 0
	for dir, staged := range assets {
		rel := filepath.FromSlash(names[dir])
		// Rejects missing, absolute and "../" paths.
		if !filepath.IsLocal(rel) {
			return n, fmt.Errorf("unsafe or missing path %q in %s", names[dir], src)
		}
		dest := filepath.Join(out, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return n, err
		}
		if err := os.Rename(staged, dest); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

func main() {
	out := flag.String("o", "", "output directory (default: ./<package name>)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: unitypack [-o dir] file.unitypackage")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	src := flag.Arg(0)
	if *out == "" {
		*out = strings.TrimSuffix(filepath.Base(src), filepath.Ext(src))
	}
	n, err := unpack(src, *out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "unitypack:", err)
		os.Exit(1)
	}
	fmt.Printf("extracted %d files to %s\n", n, *out)
}
