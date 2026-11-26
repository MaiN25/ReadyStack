package inventory

import (
	"bytes"
	"strings"
	"testing"
)

func TestMigrationGuide(t *testing.T) {
	win := Snapshot{OS: "windows", Tools: []Tool{{ID: "git", Status: "installed", Version: "2.0"}, {ID: "node", Status: "installed", Version: "20.0"}, {ID: "go", Status: "not_found"}}}
	mac := Snapshot{OS: "darwin", Tools: []Tool{{ID: "git", Status: "installed", Version: "2.1"}, {ID: "node", Status: "unknown"}}}
	var out bytes.Buffer
	if err := MigrationGuide(&out, win, mac); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"2.1", "Mac result unknown", "Modifier Keys", "does not copy files"} {
		if !strings.Contains(out.String(), expected) {
			t.Errorf("missing %q", expected)
		}
	}
	if strings.Contains(out.String(), `Review "go"`) {
		t.Fatal("included a tool not found on Windows")
	}
	if err := MigrationGuide(&out, mac, win); err == nil {
		t.Fatal("accepted reversed platforms")
	}
}
