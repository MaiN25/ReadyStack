package planning

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestInstallSelectionAndFailures(t *testing.T) {
	p := Plan{Apps: []App{{Name: "Google Chrome"}, {Name: "Google Chrome"}, {Name: "Unknown"}, {Name: "Mozilla Firefox"}}, Repositories: []RepositorySelection{{Name: "repo"}}, Keyboard: "windows_like"}
	var out bytes.Buffer
	var calls []string
	err := InstallApps(strings.NewReader("yes\n"), &out, p, func(c Cask) (bool, error) { return c.Token == "firefox", nil }, func(c Cask) error { calls = append(calls, c.Token); return errors.New("failed") })
	if err == nil || len(calls) != 1 || calls[0] != "google-chrome" {
		t.Fatalf("calls %v error %v", calls, err)
	}
	for _, s := range []string{"Already present: Firefox", "Not supported yet", "no repositories will be transferred", "Failed: Google Chrome"} {
		if !strings.Contains(out.String(), s) {
			t.Errorf("missing %q", s)
		}
	}
}
func TestInstallCancelled(t *testing.T) {
	called := false
	err := InstallApps(strings.NewReader("no\n"), &bytes.Buffer{}, Plan{Apps: []App{{Name: "Google Chrome"}}}, func(Cask) (bool, error) { return false, nil }, func(Cask) error { called = true; return nil })
	if err != nil || called {
		t.Fatalf("err %v called %v", err, called)
	}
}
