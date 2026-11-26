package planning

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Catalog entries are maintained by ReadyStack; plan files never supply commands.
type Cask struct{ Name, Token, Bundle string }

var catalog = map[string]Cask{
	"google chrome":                       {"Google Chrome", "google-chrome", "Google Chrome.app"},
	"microsoft visual studio code":        {"Visual Studio Code", "visual-studio-code", "Visual Studio Code.app"},
	"microsoft visual studio code (user)": {"Visual Studio Code", "visual-studio-code", "Visual Studio Code.app"},
	"mozilla firefox":                     {"Firefox", "firefox", "Firefox.app"},
}

func ResolveApps(apps []App) ([]Cask, []App) {
	var supported []Cask
	var unsupported []App
	seen := map[string]bool{}
	for _, a := range apps {
		c, ok := catalog[strings.ToLower(strings.TrimSpace(a.Name))]
		if !ok {
			unsupported = append(unsupported, a)
			continue
		}
		if !seen[c.Token] {
			supported = append(supported, c)
			seen[c.Token] = true
		}
	}
	return supported, unsupported
}

// InstallApps uses an injected runner so the decision and failure paths are testable.
func InstallApps(in io.Reader, out io.Writer, p Plan, present func(Cask) (bool, error), install func(Cask) error) error {
	supported, unsupported := ResolveApps(p.Apps)
	var pending []Cask
	for _, c := range supported {
		yes, err := present(c)
		if err != nil {
			return fmt.Errorf("check %s: %w", c.Name, err)
		}
		if yes {
			fmt.Fprintf(out, "Already present: %s (skipped)\n", c.Name)
		} else {
			pending = append(pending, c)
		}
	}
	for _, a := range unsupported {
		fmt.Fprintf(out, "Not supported yet: %q (no installation attempted)\n", a.Name)
	}
	if len(p.Repositories) > 0 {
		fmt.Fprintf(out, "%d repositories still need a transfer method; no repositories will be transferred.\n", len(p.Repositories))
	}
	if p.Keyboard != "mac_defaults" {
		fmt.Fprintln(out, "Keyboard settings still need attention; no key mappings will be changed.")
	}
	if len(pending) == 0 {
		fmt.Fprintln(out, "No supported apps to install.")
		return nil
	}
	fmt.Fprintln(out, "The following apps will be installed with Homebrew; current Mac versions may differ from Windows:")
	for _, c := range pending {
		fmt.Fprintf(out, "  - %s (cask: %s)\n", c.Name, c.Token)
	}
	fmt.Fprint(out, "Type yes to continue: ")
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && len(line) == 0 {
		return fmt.Errorf("installation cancelled: %w", err)
	}
	if strings.TrimSpace(strings.ToLower(line)) != "yes" {
		fmt.Fprintln(out, "Cancelled; no apps installed.")
		return nil
	}
	var failures int
	for _, c := range pending {
		fmt.Fprintf(out, "Installing %s...\n", c.Name)
		if err := install(c); err != nil {
			failures++
			fmt.Fprintf(out, "Failed: %s: %v\n", c.Name, err)
		} else {
			fmt.Fprintf(out, "Installed: %s (Homebrew reported success)\n", c.Name)
		}
	}
	if failures > 0 {
		return fmt.Errorf("%d installation(s) failed; review output above", failures)
	}
	return nil
}
