package planning

import (
	"bytes"
	"strings"
	"testing"
)

func TestPlanReview(t *testing.T) {
	data := `{"schema_version":1,"created_at":"2026-01-01T00:00:00Z","source_os":"windows","destination_os":"darwin","apps":[{"name":"Example","version":"1.0"}],"repositories":[{"name":"project","transfer":"undecided"}],"keyboard_preference":"windows_like"}`
	p, err := ReadPlan(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = Review(&out, p); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Example", "project", "No mapping has been applied", "cannot yet be transferred"} {
		if !strings.Contains(out.String(), s) {
			t.Errorf("missing %q", s)
		}
	}
	for _, bad := range []string{strings.Replace(data, `"schema_version":1`, `"schema_version":2`, 1), data + ` {}`, strings.Replace(data, `"undecided"`, `"copy"`, 1)} {
		if _, err := ReadPlan(strings.NewReader(bad)); err == nil {
			t.Error("accepted invalid plan")
		}
	}
}
