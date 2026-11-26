package planning

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistryParser(t *testing.T) {
	s := `HKEY_LOCAL_MACHINE\Software\App
    DisplayName    REG_SZ    Sample App
    DisplayVersion    REG_SZ    1.2
    Secret    REG_SZ    never-copy-this
HKEY_LOCAL_MACHINE\Software\Other
    DisplayName    REG_SZ    Another App
`
	a := ParseRegistry(strings.NewReader(s))
	if len(a) != 2 || a[0].Name != "Sample App" || a[0].Version != "1.2" {
		t.Fatalf("unexpected: %+v", a)
	}
}
func TestRepoDiscovery(t *testing.T) {
	root := t.TempDir()
	for _, p := range []string{"one/.git", "node_modules/ignored/.git", ".hidden/ignored/.git"} {
		if err := os.MkdirAll(filepath.Join(root, p), 0700); err != nil {
			t.Fatal(err)
		}
	}
	repos, _, err := DiscoverRepos(root)
	if err != nil || len(repos) != 1 || repos[0].Name != "one" {
		t.Fatalf("%+v %v", repos, err)
	}
}
func TestInteractiveSelectionAndNoPaths(t *testing.T) {
	d := Discovery{Apps: []App{{Name: "App", Version: "1"}}, Repos: []Repo{{Name: "project", Path: `C:\Users\private\project`}}}
	var out bytes.Buffer
	p, err := Interactive(strings.NewReader("1\n1\n2\n"), &out, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Apps) != 1 || len(p.Repositories) != 1 || p.Keyboard != "windows_like" {
		t.Fatalf("%+v", p)
	}
	path := filepath.Join(t.TempDir(), "plan.json")
	if err := WriteNew(path, p); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "private") {
		t.Fatal("plan contains local path")
	}
	if err := WriteNew(path, p); err == nil {
		t.Fatal("overwrote plan")
	}
}
func TestSelectInvalidAndDeduplicate(t *testing.T) {
	if _, err := Select("0", 2); err == nil {
		t.Fatal("accepted zero")
	}
	v, err := Select("2, 2,1", 2)
	if err != nil || len(v) != 2 || v[0] != 1 {
		t.Fatalf("%v %v", v, err)
	}
}
