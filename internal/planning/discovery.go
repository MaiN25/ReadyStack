// Package planning creates a reviewable, portable migration plan.
package planning

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

type App struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
}
type Repo struct {
	Name string
	Path string
}
type Discovery struct {
	Apps     []App
	Repos    []Repo
	Warnings []string
}

// ParseRegistry reads only display names and versions from uninstall entries.
func ParseRegistry(r io.Reader) []App {
	var apps []App
	var current App
	flush := func() {
		if current.Name != "" {
			apps = append(apps, current)
		}
		current = App{}
	}
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 4096), 1024*1024)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if strings.HasPrefix(line, `HKEY_`) {
			flush()
			continue
		}
		for _, field := range []struct {
			key    string
			target *string
		}{{"DisplayName", &current.Name}, {"DisplayVersion", &current.Version}} {
			if strings.HasPrefix(line, field.key+" ") || strings.HasPrefix(line, field.key+"\t") {
				parts := strings.SplitN(line, "REG_SZ", 2)
				if len(parts) == 2 {
					*field.target = strings.TrimSpace(parts[1])
				}
			}
		}
	}
	flush()
	return apps
}

func DiscoverApps(ctx context.Context) ([]App, []string) {
	if runtime.GOOS != "windows" {
		return nil, []string{"Installed app discovery currently supports Windows only."}
	}
	keys := []string{`HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall`, `HKLM\Software\Microsoft\Windows\CurrentVersion\Uninstall`, `HKLM\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`}
	var all []App
	var warnings []string
	for _, key := range keys {
		c, cancel := context.WithTimeout(ctx, 15*time.Second)
		out, err := exec.CommandContext(c, "reg.exe", "query", key, "/s").Output()
		cancel()
		if err != nil {
			warnings = append(warnings, "Could not read an installed-app registry location; the list may be incomplete.")
			continue
		}
		all = append(all, ParseRegistry(strings.NewReader(string(out)))...)
	}
	seen := map[string]bool{}
	apps := make([]App, 0, len(all))
	for _, a := range all {
		key := strings.ToLower(a.Name) + "\x00" + a.Version
		if !seen[key] {
			seen[key] = true
			apps = append(apps, a)
		}
	}
	sort.Slice(apps, func(i, j int) bool { return strings.ToLower(apps[i].Name) < strings.ToLower(apps[j].Name) })
	return apps, warnings
}

// DiscoverRepos searches only a user-supplied root, without following symlinks.
func DiscoverRepos(root string) ([]Repo, []string, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, nil, err
	}
	if !info.IsDir() {
		return nil, nil, fmt.Errorf("repository search root is not a directory")
	}
	var repos []Repo
	var warnings []string
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			warnings = append(warnings, "Some folders could not be inspected; repository results may be incomplete.")
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		if path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" || d.Name() == "vendor") {
			return filepath.SkipDir
		}
		if _, e := os.Stat(filepath.Join(path, ".git")); e == nil {
			repos = append(repos, Repo{Name: filepath.Base(path), Path: path})
			return filepath.SkipDir
		}
		return nil
	})
	sort.Slice(repos, func(i, j int) bool { return repos[i].Path < repos[j].Path })
	return repos, warnings, err
}
