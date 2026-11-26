// Package inventory discovers a small, explicit set of tools available on PATH.
package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

const SchemaVersion = 1

type Tool struct {
	ID      string `json:"id"`
	Version string `json:"version,omitempty"`
	Status  string `json:"status"`
}
type Snapshot struct {
	SchemaVersion int       `json:"schema_version"`
	CapturedAt    time.Time `json:"captured_at"`
	OS            string    `json:"os"`
	Arch          string    `json:"arch"`
	Tools         []Tool    `json:"tools"`
}
type Probe struct {
	ID, Command string
	Args        []string
}

var Probes = []Probe{
	{"git", "git", []string{"--version"}}, {"go", "go", []string{"version"}},
	{"node", "node", []string{"--version"}}, {"npm", "npm", []string{"--version"}},
	{"python", "python", []string{"--version"}}, {"rustc", "rustc", []string{"--version"}},
	{"cargo", "cargo", []string{"--version"}}, {"java", "java", []string{"-version"}},
	{"dotnet", "dotnet", []string{"--version"}}, {"docker", "docker", []string{"--version"}},
}

// Only a version token is retained; arbitrary command output and paths are discarded.
var versionPattern = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])v?([0-9]+(?:\.[0-9]+)+(?:[-+][0-9a-z.-]+)?)`)

func ParseVersion(s string) string {
	m := versionPattern.FindStringSubmatch(s)
	if len(m) > 1 {
		return m[1]
	}
	return ""
}

type Runner func(context.Context, Probe) (string, error)

func RunProbe(ctx context.Context, p Probe) (string, error) {
	cmd := exec.CommandContext(ctx, p.Command, p.Args...)
	// Bound retained output, including stderr (java writes its version there).
	w := &limitedWriter{remaining: 4096}
	cmd.Stdout = w
	cmd.Stderr = w
	err := cmd.Run()
	return w.buf.String(), err
}

type limitedWriter struct {
	buf       strings.Builder
	remaining int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	n := len(p)
	if len(p) > w.remaining {
		p = p[:w.remaining]
	}
	w.buf.Write(p)
	w.remaining -= len(p)
	return n, nil
}

func Scan(ctx context.Context, probes []Probe, run Runner) Snapshot {
	s := Snapshot{SchemaVersion: SchemaVersion, CapturedAt: time.Now().UTC(), OS: runtime.GOOS, Arch: runtime.GOARCH, Tools: make([]Tool, 0, len(probes))}
	for _, p := range probes {
		t := Tool{ID: p.ID, Status: "unknown"}
		c, cancel := context.WithTimeout(ctx, 3*time.Second)
		out, err := run(c, p)
		cancel()
		if errors.Is(err, exec.ErrNotFound) {
			t.Status = "not_found"
		} else if err == nil {
			t.Version = ParseVersion(out)
			if t.Version != "" {
				t.Status = "installed"
			}
		}
		s.Tools = append(s.Tools, t)
	}
	sort.Slice(s.Tools, func(i, j int) bool { return s.Tools[i].ID < s.Tools[j].ID })
	return s
}
func Read(r io.Reader) (Snapshot, error) {
	var s Snapshot
	d := json.NewDecoder(r)
	if err := d.Decode(&s); err != nil {
		return s, err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return s, fmt.Errorf("unexpected data after snapshot")
	}
	if s.SchemaVersion != SchemaVersion {
		return s, fmt.Errorf("unsupported schema version %d", s.SchemaVersion)
	}
	if s.Tools == nil {
		return s, errors.New("missing tools")
	}
	seen := map[string]bool{}
	for _, t := range s.Tools {
		if t.ID == "" || seen[t.ID] {
			return s, errors.New("empty or duplicate tool ID")
		}
		seen[t.ID] = true
		if t.Status != "installed" && t.Status != "not_found" && t.Status != "unknown" {
			return s, fmt.Errorf("invalid status for %s", t.ID)
		}
		if t.Status == "installed" && t.Version == "" {
			return s, fmt.Errorf("missing version for %s", t.ID)
		}
	}
	return s, nil
}
