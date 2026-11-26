// Package transfer handles explicitly selected data, not automatic app discovery.
package transfer

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const maxFileSize = 256 << 20
const maxTotalSize = 1 << 30
const maxFiles = 10000
const manifestName = "readystack-manifest.json"

type Manifest struct {
	Version int      `json:"version"`
	Files   []string `json:"files"`
	Skipped int      `json:"skipped"`
}
type sourceFile struct {
	abs, name string
	size      int64
}

func excluded(name string) bool {
	n := strings.ToLower(name)
	if n == ".git" || n == ".ssh" || n == ".aws" || n == "node_modules" || n == ".env" || strings.HasPrefix(n, ".env.") || n == "credentials" || n == "credentials.json" || n == "id_rsa" || n == "id_ed25519" {
		return true
	}
	for _, suffix := range []string{".pem", ".key", ".p12", ".pfx", ".kdbx"} {
		if strings.HasSuffix(n, suffix) {
			return true
		}
	}
	return false
}

// Pack creates a new zip from a user-selected folder, excluding common secret locations.
func Pack(root, dest string) (Manifest, error) {
	m := Manifest{Version: 1, Files: []string{}}
	root, err := filepath.Abs(root)
	if err != nil {
		return m, err
	}
	dest, err = filepath.Abs(dest)
	if err != nil {
		return m, err
	}
	info, err := os.Lstat(root)
	if err != nil {
		return m, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return m, fmt.Errorf("source must be a real directory")
	}
	rel, err := filepath.Rel(root, dest)
	if err != nil {
		return m, err
	}
	if rel == "." || (!strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != "..") {
		return m, fmt.Errorf("package must be outside the source folder")
	}
	var files []sourceFile
	var total int64
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if p == root {
			return nil
		}
		if excluded(d.Name()) {
			m.Skipped++
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			m.Skipped++
			return nil
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if !info.Mode().IsRegular() {
			m.Skipped++
			return nil
		}
		if info.Size() > maxFileSize {
			return fmt.Errorf("a file exceeds the package size limit")
		}
		total += info.Size()
		if total > maxTotalSize || len(files) >= maxFiles {
			return fmt.Errorf("package exceeds size or file count limit")
		}
		r, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		name := "data/" + filepath.ToSlash(r)
		files = append(files, sourceFile{p, name, info.Size()})
		m.Files = append(m.Files, name)
		return nil
	})
	if err != nil {
		return m, err
	}
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return m, err
	}
	success := false
	defer func() {
		f.Close()
		if !success {
			os.Remove(dest)
		}
	}()
	z := zip.NewWriter(f)
	mw, err := z.Create(manifestName)
	if err != nil {
		return m, err
	}
	if err = json.NewEncoder(mw).Encode(m); err != nil {
		return m, err
	}
	for _, entry := range files {
		src, e := os.Open(entry.abs)
		if e != nil {
			return m, e
		}
		w, e := z.Create(entry.name)
		if e != nil {
			src.Close()
			return m, e
		}
		n, e := io.Copy(w, io.LimitReader(src, entry.size+1))
		src.Close()
		if e != nil {
			return m, e
		}
		if n != entry.size {
			return m, fmt.Errorf("source changed while packaging; retry")
		}
	}
	if err = z.Close(); err != nil {
		return m, err
	}
	if err = f.Close(); err != nil {
		return m, err
	}
	success = true
	return m, nil
}

// Restore extracts validated regular files into a new directory; existing files are never replaced.
func Restore(archive, dest string) (int, error) {
	z, err := zip.OpenReader(archive)
	if err != nil {
		return 0, err
	}
	defer z.Close()
	var total uint64
	seen := map[string]bool{}
	var files []*zip.File
	var manifest *zip.File
	manifestCount := 0
	for _, f := range z.File {
		if f.Name == manifestName {
			manifestCount++
			manifest = f
			continue
		}
		name := f.Name
		if !strings.HasPrefix(name, "data/") || path.Clean(name) != name || strings.ContainsAny(name, `\:`) || strings.HasSuffix(name, "/") || f.Mode()&os.ModeType != 0 {
			return 0, fmt.Errorf("unsafe package entry")
		}
		parts := strings.Split(strings.TrimPrefix(name, "data/"), "/")
		for _, part := range parts {
			if part == "" || part == "." || part == ".." || excluded(part) {
				return 0, fmt.Errorf("unsafe package entry")
			}
		}
		key := strings.ToLower(name)
		if seen[key] {
			return 0, fmt.Errorf("duplicate package entry")
		}
		seen[key] = true
		if f.UncompressedSize64 > maxFileSize {
			return 0, fmt.Errorf("file exceeds size limit")
		}
		total += f.UncompressedSize64
		if total > maxTotalSize || len(files) >= maxFiles {
			return 0, fmt.Errorf("package exceeds size or file count limit")
		}
		files = append(files, f)
	}
	if manifestCount != 1 {
		return 0, fmt.Errorf("missing or duplicate manifest")
	}
	if manifest.UncompressedSize64 > 2<<20 {
		return 0, fmt.Errorf("manifest too large")
	}
	mr, err := manifest.Open()
	if err != nil {
		return 0, err
	}
	var m Manifest
	err = json.NewDecoder(io.LimitReader(mr, 2<<20)).Decode(&m)
	mr.Close()
	if err != nil || m.Version != 1 || len(m.Files) != len(files) {
		return 0, fmt.Errorf("invalid package manifest")
	}
	listed := map[string]bool{}
	for _, name := range m.Files {
		key := strings.ToLower(name)
		if listed[key] || !seen[key] {
			return 0, fmt.Errorf("package does not match manifest")
		}
		listed[key] = true
	}
	if err = os.Mkdir(dest, 0700); err != nil {
		return 0, fmt.Errorf("destination must be a new folder: %w", err)
	}
	for _, f := range files {
		target := filepath.Join(dest, filepath.FromSlash(strings.TrimPrefix(f.Name, "data/")))
		if err = os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return 0, err
		}
		r, e := f.Open()
		if e != nil {
			return 0, e
		}
		out, e := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			r.Close()
			return 0, e
		}
		_, e = io.Copy(out, io.LimitReader(r, int64(f.UncompressedSize64)+1))
		r.Close()
		closeErr := out.Close()
		if e != nil {
			return 0, e
		}
		if closeErr != nil {
			return 0, closeErr
		}
	}
	return len(files), nil
}
