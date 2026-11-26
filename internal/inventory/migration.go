package inventory

import (
	"fmt"
	"io"
)

// MigrationGuide compares observed PATH tools and prints a reviewable checklist.
func MigrationGuide(w io.Writer, windows, mac Snapshot) error {
	if windows.OS != "windows" || mac.OS != "darwin" {
		return fmt.Errorf("expected a Windows snapshot followed by a macOS snapshot")
	}
	macTools := make(map[string]Tool, len(mac.Tools))
	for _, tool := range mac.Tools {
		macTools[tool.ID] = tool
	}
	if _, err := fmt.Fprint(w, "# Windows to Mac migration checklist\n\n## Developer tools\n\nThis compares tools visible on PATH, not every installed application. Verify versions and project requirements before installing anything.\n"); err != nil {
		return err
	}
	for _, tool := range windows.Tools {
		if tool.Status != "installed" {
			continue
		}
		other, ok := macTools[tool.ID]
		status := "not checked on Mac"
		if ok {
			switch other.Status {
			case "installed":
				status = "detected on Mac (version " + fmt.Sprintf("%q", other.Version) + ")"
			case "not_found":
				status = "not found on Mac PATH"
			default:
				status = "Mac result unknown; check manually"
			}
		}
		if _, err := fmt.Fprintf(w, "- [ ] Review %q: Windows version %q; %s.\n", tool.ID, tool.Version, status); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, `
## Keyboard and navigation

- [ ] Try Command-C / Command-V for copy and paste, Command-Tab for switching apps, and Command-Space for Spotlight. Shortcuts vary by app.
- [ ] To adjust modifier keys, open System Settings > Keyboard > Keyboard Shortcuts > Modifier Keys. Select the keyboard and review the mappings before changing them. Restore Defaults reverses those changes. Swapping Control and Command affects other shortcuts too; it does not reproduce all Windows shortcuts.
- [ ] Review Apple's guides: https://support.apple.com/en-us/guide/mac-help/mchlp1011/mac and https://support.apple.com/en-us/102650

## Files and settings

- [ ] Choose the projects and documents you want to move. Copy them using a method you trust, then verify they open on the Mac before removing originals.
- [ ] Review application-specific export and import options for browser bookmarks, editor settings, and other preferences. Check the contents before transferring.
- [ ] Recreate credentials through each service's supported sign-in or migration process. Do not include passwords, API keys, SSH private keys, or other secrets in a general transfer package.

ReadyStack does not copy files, install software, or change Mac settings in this version.`)
	return err
}
