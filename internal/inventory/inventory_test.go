package inventory

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestParseVersion(t *testing.T) {
	for _, tc := range []struct{ in, want string }{{"git version 2.45.1.windows.1", "2.45.1"}, {"v20.11.0", "20.11.0"}, {"openjdk version \"21.0.2\"", "21.0.2"}, {"private /home/user", ""}} {
		if got := ParseVersion(tc.in); got != tc.want {
			t.Errorf("%q: got %q want %q", tc.in, got, tc.want)
		}
	}
}
func TestScanStatesAndPrivacy(t *testing.T) {
	p := []Probe{{ID: "z"}, {ID: "a"}, {ID: "b"}, {ID: "c"}}
	s := Scan(context.Background(), p, func(_ context.Context, p Probe) (string, error) {
		switch p.ID {
		case "z":
			return "version 1.2.3 /home/person secret", nil
		case "a":
			return "", exec.ErrNotFound
		case "b":
			return "oops secret", errors.New("failed")
		default:
			return "no version", nil
		}
	})
	if len(s.Tools) != 4 || s.Tools[0].Status != "not_found" || s.Tools[1].Status != "unknown" || s.Tools[2].Status != "unknown" || s.Tools[3].Version != "1.2.3" {
		t.Fatalf("unexpected: %+v", s.Tools)
	}
}
func TestReadValidation(t *testing.T) {
	for _, s := range []string{`{"schema_version":2,"tools":[]}`, `{"schema_version":1,"tools":[{"id":"x","status":"installed"}]}`, `{"schema_version":1,"tools":[]} {}`, `{"schema_version":1,"tools":[{"id":"x","status":"unknown"},{"id":"x","status":"unknown"}]}`} {
		if _, err := Read(strings.NewReader(s)); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
func TestDiff(t *testing.T) {
	a := Snapshot{Tools: []Tool{{ID: "git", Status: "installed", Version: "1.0"}, {ID: "old", Status: "unknown"}}}
	b := Snapshot{Tools: []Tool{{ID: "git", Status: "installed", Version: "2.0"}, {ID: "new", Status: "not_found"}}}
	d := Diff(a, b)
	if len(d.Changes) != 3 || d.Changes[0].ID != "git" || d.Changes[1].Before != nil || d.Changes[2].After != nil {
		t.Fatalf("unexpected: %+v", d)
	}
}
