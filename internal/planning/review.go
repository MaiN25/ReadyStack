package planning

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// ReadPlan rejects unsupported and incomplete plans before presenting them.
func ReadPlan(r io.Reader) (Plan, error) {
	var p Plan
	d := json.NewDecoder(io.LimitReader(r, 4<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		return p, fmt.Errorf("invalid plan: %w", err)
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return p, fmt.Errorf("unexpected data after plan")
	}
	if p.SchemaVersion != 1 || p.SourceOS != "windows" || p.DestinationOS != "darwin" {
		return p, fmt.Errorf("unsupported plan version or platforms")
	}
	if p.Apps == nil || p.Repositories == nil || p.CreatedAt.IsZero() {
		return p, fmt.Errorf("plan is missing required fields")
	}
	if p.Keyboard != "decide_on_mac" && p.Keyboard != "mac_defaults" && p.Keyboard != "windows_like" {
		return p, fmt.Errorf("invalid keyboard preference")
	}
	for _, a := range p.Apps {
		if strings.TrimSpace(a.Name) == "" {
			return p, fmt.Errorf("application name is missing")
		}
	}
	for _, r := range p.Repositories {
		if strings.TrimSpace(r.Name) == "" || r.Transfer != "undecided" {
			return p, fmt.Errorf("invalid repository selection")
		}
	}
	return p, nil
}

func Review(w io.Writer, p Plan) error {
	if _, err := fmt.Fprintln(w, "Windows-to-Mac plan review\nNo changes have been made.\n\nApplications selected:"); err != nil {
		return err
	}
	if len(p.Apps) == 0 {
		fmt.Fprintln(w, "  None")
	}
	for _, a := range p.Apps {
		c, ok := catalog[strings.ToLower(strings.TrimSpace(a.Name))]
		if ok {
			fmt.Fprintf(w, "  - %q: supported as %s via Homebrew (%s); not checked on this Mac.\n", a.Name, c.Name, c.Token)
		} else {
			fmt.Fprintf(w, "  - %q (Windows version %q): not supported yet.\n", a.Name, a.Version)
		}
	}
	fmt.Fprintln(w, "\nRepositories selected:")
	if len(p.Repositories) == 0 {
		fmt.Fprintln(w, "  None")
	}
	for _, repo := range p.Repositories {
		fmt.Fprintf(w, "  - %q: transfer method and destination still need to be chosen.\n", repo.Name)
	}
	fmt.Fprintln(w, "\nKeyboard:")
	switch p.Keyboard {
	case "mac_defaults":
		fmt.Fprintln(w, "  Keep Mac defaults (no changes needed).")
	case "windows_like":
		fmt.Fprintln(w, "  Explore Windows-like shortcuts in System Settings > Keyboard > Keyboard Shortcuts > Modifier Keys. No mapping has been applied.")
	default:
		fmt.Fprintln(w, "  Decide on the Mac.")
	}
	_, err := fmt.Fprintln(w, "\nUse install-apps on a Mac to review and install supported apps. Repositories and settings cannot yet be transferred or applied.")
	return err
}
