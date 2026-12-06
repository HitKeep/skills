// Command skillpack emits deterministic AgentSkills v0.2 public artifacts
// (index.json and per-skill .zip archives) and an optional native bundle zip.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/HitKeep/skills"
)

func main() {
	publicDir := flag.String("public-dir", "", "new output directory for index.json and <skill>.zip files")
	baseURL := flag.String("base-url", "", "absolute HTTPS directory URL hosting <skill>.zip files")
	bundleZip := flag.String("bundle", "", "optional output path for hitkeep-analytics-<version>.zip")
	flag.Parse()

	if *publicDir != "" {
		if err := writePublic(*publicDir, *baseURL); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if *bundleZip != "" {
		if err := writeBundle(*bundleZip); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if *publicDir == "" && *bundleZip == "" {
		fmt.Fprintln(os.Stderr, "specify -public-dir and/or -bundle")
		os.Exit(2)
	}
}

func writePublic(dir, base string) error {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if !strings.HasPrefix(base, "https://") {
		return fmt.Errorf("base-url must be an https:// URL")
	}
	idx, err := skills.PublicIndex(base)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for i, s := range idx.Skills {
		raw, err := skills.PublicArchive(s.Name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, s.Name+".zip"), raw, 0o644); err != nil {
			return err
		}
		idx.Skills[i].URL = base + "/" + s.Name + ".zip"
	}
	rawIdx, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "index.json"), append(rawIdx, '\n'), 0o644)
}

func writeBundle(outPath string) error {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	addFile := func(src, dst string) error {
		raw, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		h := &zip.FileHeader{
			Name:     "hitkeep-analytics/" + dst,
			Method:   zip.Store,
			Modified: time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC),
		}
		h.SetMode(0o644)
		w, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		_, err = w.Write(raw)
		return err
	}

	for _, rootFile := range []string{"LICENSE", "README.md", "plugin.json", ".claude-plugin/plugin.json"} {
		if err := addFile(rootFile, rootFile); err != nil {
			return err
		}
	}
	if err := filepath.WalkDir("skills", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return addFile(path, filepath.ToSlash(path))
	}); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(outPath, buf.Bytes(), 0o644)
}
