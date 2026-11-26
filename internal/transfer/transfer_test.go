package transfer

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackRestoreAndExclusions(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "source")
	if err := os.MkdirAll(filepath.Join(src, "settings"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"settings/config.json": "hello", ".env": "secret", "private.key": "secret"} {
		if err := os.WriteFile(filepath.Join(src, filepath.FromSlash(name)), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	archive := filepath.Join(base, "data.zip")
	m, err := Pack(src, archive)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Files) != 1 || m.Skipped != 2 {
		t.Fatalf("%+v", m)
	}
	dest := filepath.Join(base, "restored")
	n, err := Restore(archive, dest)
	if err != nil || n != 1 {
		t.Fatalf("%d %v", n, err)
	}
	b, err := os.ReadFile(filepath.Join(dest, "settings", "config.json"))
	if err != nil || string(b) != "hello" {
		t.Fatalf("%q %v", b, err)
	}
	if _, err = Restore(archive, dest); err == nil {
		t.Fatal("overwrote destination")
	}
	if _, err = Pack(src, filepath.Join(src, "bad.zip")); err == nil {
		t.Fatal("allowed package in source")
	}
}
func TestRejectTraversal(t *testing.T) {
	base := t.TempDir()
	p := filepath.Join(base, "bad.zip")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	w, _ := z.Create(manifestName)
	w.Write([]byte(`{"version":1,"files":["data/../evil"]}`))
	w, _ = z.Create("data/../evil")
	w.Write([]byte("bad"))
	z.Close()
	f.Close()
	_, err = Restore(p, filepath.Join(base, "new"))
	if err == nil || !strings.Contains(err.Error(), "unsafe") {
		t.Fatalf("%v", err)
	}
}
