package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/MaiN25/ReadyStack/internal/inventory"
	"github.com/MaiN25/ReadyStack/internal/planning"
	"github.com/MaiN25/ReadyStack/internal/transfer"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "install-apps" {
		if err := installApps(os.Args[2:], os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "readystack:", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "plan" {
		if err := plan(os.Args[2:], os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "readystack:", err)
			os.Exit(1)
		}
		return
	}
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "readystack:", err)
		os.Exit(1)
	}
}
func run(args []string, w io.Writer) error {
	if len(args) == 3 && args[0] == "pack-data" {
		m, err := transfer.Pack(args[1], args[2])
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(w, "Package created: %d files; %d items excluded. Review it before transferring; exclusions cannot detect every secret.\n", len(m.Files), m.Skipped)
		return err
	}
	if len(args) == 3 && args[0] == "restore-data" {
		n, err := transfer.Restore(args[1], args[2])
		if err != nil {
			return fmt.Errorf("restore may have left a partial new folder: %w", err)
		}
		_, err = fmt.Fprintf(w, "Restored %d files to a new folder. App-specific import or adaptation may still be required.\n", n)
		return err
	}
	if len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h") {
		_, err := fmt.Fprintln(w, "Usage: readystack scan | diff BEFORE AFTER | migrate WINDOWS MAC | plan REPO_ROOT OUTPUT | review PLAN | install-apps PLAN | pack-data SOURCE OUTPUT.zip | restore-data PACKAGE.zip NEW_FOLDER")
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if len(args) == 2 && args[0] == "review" {
		f, err := os.Open(args[1])
		if err != nil {
			return err
		}
		defer f.Close()
		p, err := planning.ReadPlan(f)
		if err != nil {
			return err
		}
		return planning.Review(w, p)
	}
	if len(args) == 1 && args[0] == "scan" {
		return enc.Encode(inventory.Scan(context.Background(), inventory.Probes, inventory.RunProbe))
	}
	if len(args) == 3 && args[0] == "diff" {
		a, err := readFile(args[1])
		if err != nil {
			return err
		}
		b, err := readFile(args[2])
		if err != nil {
			return err
		}
		return enc.Encode(inventory.Diff(a, b))
	}
	if len(args) == 3 && args[0] == "migrate" {
		windows, err := readFile(args[1])
		if err != nil {
			return err
		}
		mac, err := readFile(args[2])
		if err != nil {
			return err
		}
		return inventory.MigrationGuide(w, windows, mac)
	}
	return fmt.Errorf("usage: readystack scan | readystack diff BEFORE.json AFTER.json | readystack migrate WINDOWS.json MAC.json")
}

func installApps(args []string, in io.Reader, out io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: readystack install-apps PLAN.json")
	}
	if runtime.GOOS != "darwin" {
		return fmt.Errorf("app installation is only supported on macOS")
	}
	f, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer f.Close()
	p, err := planning.ReadPlan(f)
	if err != nil {
		return err
	}
	brew, err := exec.LookPath("brew")
	if err != nil {
		return fmt.Errorf("Homebrew is required; install it separately from https://brew.sh, then retry")
	}
	// Check both standard app locations and Homebrew's receipt before installing.
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	output, err := exec.Command(brew, "list", "--cask", "--versions").Output()
	if err != nil {
		return fmt.Errorf("cannot check Homebrew installations: %w", err)
	}
	installed := map[string]bool{}
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 {
			installed[fields[0]] = true
		}
	}
	present := func(c planning.Cask) (bool, error) {
		for _, dir := range []string{"/Applications", filepath.Join(home, "Applications")} {
			_, e := os.Stat(filepath.Join(dir, c.Bundle))
			if e == nil {
				return true, nil
			}
			if !os.IsNotExist(e) {
				return false, e
			}
		}
		return installed[c.Token], nil
	}
	install := func(c planning.Cask) error {
		cmd := exec.Command(brew, "install", "--cask", c.Token)
		cmd.Stdin = in
		cmd.Stdout = out
		cmd.Stderr = out
		return cmd.Run()
	}
	return planning.InstallApps(in, out, p, present, install)
}

func plan(args []string, in io.Reader, out io.Writer) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: readystack plan REPO_ROOT OUTPUT.json")
	}
	if runtime.GOOS != "windows" {
		return fmt.Errorf("plan discovery currently runs on Windows only")
	}
	fmt.Fprintln(out, "Searching installed app registry entries and the repository folder you specified. No files will be copied or changed.")
	apps, warnings := planning.DiscoverApps(context.Background())
	repos, repoWarnings, err := planning.DiscoverRepos(args[0])
	if err != nil {
		return fmt.Errorf("search repositories: %w", err)
	}
	for _, warning := range append(warnings, repoWarnings...) {
		fmt.Fprintln(out, "Warning:", warning)
	}
	p, err := planning.Interactive(in, out, planning.Discovery{Apps: apps, Repos: repos})
	if err != nil {
		return err
	}
	if err := planning.WriteNew(args[1], p); err != nil {
		return fmt.Errorf("save plan: %w", err)
	}
	_, err = fmt.Fprintln(out, "Plan saved. It records selections only; it cannot yet install, copy, or restore them on a Mac.")
	return err
}
func readFile(path string) (inventory.Snapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return inventory.Snapshot{}, err
	}
	defer f.Close()
	return inventory.Read(f)
}
