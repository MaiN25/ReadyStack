package planning

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type Plan struct {
	SchemaVersion int                   `json:"schema_version"`
	CreatedAt     time.Time             `json:"created_at"`
	SourceOS      string                `json:"source_os"`
	DestinationOS string                `json:"destination_os"`
	Apps          []App                 `json:"apps"`
	Repositories  []RepositorySelection `json:"repositories"`
	Keyboard      string                `json:"keyboard_preference"`
}
type RepositorySelection struct {
	Name     string `json:"name"`
	Transfer string `json:"transfer"`
}

// Select accepts comma-separated item numbers or "none"; no implicit selections.
func Select(s string, count int) ([]int, error) {
	s = strings.TrimSpace(s)
	if strings.EqualFold(s, "none") {
		return []int{}, nil
	}
	if s == "" {
		return nil, fmt.Errorf("enter item numbers or none")
	}
	var selected []int
	seen := map[int]bool{}
	for _, piece := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(piece))
		if err != nil || n < 1 || n > count {
			return nil, fmt.Errorf("invalid selection %q", piece)
		}
		if !seen[n] {
			selected = append(selected, n-1)
			seen[n] = true
		}
	}
	return selected, nil
}
func ask(r *bufio.Reader, w io.Writer, prompt string, count int) ([]int, error) {
	for {
		if _, err := fmt.Fprint(w, prompt); err != nil {
			return nil, err
		}
		line, err := r.ReadString('\n')
		if err != nil && len(line) == 0 {
			return nil, fmt.Errorf("selection cancelled: %w", err)
		}
		values, e := Select(line, count)
		if e == nil {
			return values, nil
		}
		if _, e = fmt.Fprintln(w, "Invalid selection; use comma-separated numbers or none."); e != nil {
			return nil, e
		}
		if err != nil {
			return nil, fmt.Errorf("selection cancelled: %w", err)
		}
	}
}
func Interactive(r io.Reader, w io.Writer, d Discovery) (Plan, error) {
	p := Plan{SchemaVersion: 1, CreatedAt: time.Now().UTC(), SourceOS: "windows", DestinationOS: "darwin", Apps: []App{}, Repositories: []RepositorySelection{}, Keyboard: "decide_on_mac"}
	input := bufio.NewReader(r)
	fmt.Fprintln(w, "Installed applications (registry entries; the list may be incomplete):")
	for i, a := range d.Apps {
		fmt.Fprintf(w, "%d. %s (%s)\n", i+1, a.Name, a.Version)
	}
	apps, err := ask(input, w, "Choose application numbers, separated by commas, or none: ", len(d.Apps))
	if err != nil {
		return p, err
	}
	for _, i := range apps {
		p.Apps = append(p.Apps, d.Apps[i])
	}
	fmt.Fprintln(w, "\nRepositories found under your chosen folder:")
	for i, repo := range d.Repos {
		fmt.Fprintf(w, "%d. %s — %s\n", i+1, repo.Name, repo.Path)
	}
	repos, err := ask(input, w, "Choose repository numbers, separated by commas, or none: ", len(d.Repos))
	if err != nil {
		return p, err
	}
	for _, i := range repos {
		p.Repositories = append(p.Repositories, RepositorySelection{Name: d.Repos[i].Name, Transfer: "undecided"})
	}
	fmt.Fprintln(w, "\nKeyboard: 1. Keep Mac defaults  2. Explore Windows-like shortcuts later")
	choice, err := ask(input, w, "Choose 1 or 2, or none to decide later: ", 2)
	if err != nil {
		return p, err
	}
	if len(choice) > 1 {
		return p, fmt.Errorf("choose only one keyboard preference")
	}
	if len(choice) == 1 {
		if choice[0] == 0 {
			p.Keyboard = "mac_defaults"
		} else {
			p.Keyboard = "windows_like"
		}
	}
	return p, nil
}

// WriteNew avoids overwriting an existing plan and uses restrictive permissions where supported.
func WriteNew(path string, p Plan) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	err = enc.Encode(p)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
