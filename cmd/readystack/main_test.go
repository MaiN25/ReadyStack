package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.json")
	b := filepath.Join(dir, "b.json")
	if err := os.WriteFile(a, []byte(`{"schema_version":1,"tools":[{"id":"git","status":"installed","version":"1.0"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte(`{"schema_version":1,"tools":[{"id":"git","status":"installed","version":"2.0"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"diff", a, b}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"2.0"`) {
		t.Fatal(out.String())
	}
	if err := run([]string{"diff", a}, &out); err == nil {
		t.Fatal("expected usage error")
	}
}
