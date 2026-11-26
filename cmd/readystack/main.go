package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/MaiN25/ReadyStack/internal/inventory"
	"github.com/MaiN25/ReadyStack/internal/planning"
	"io"
	"os"
	"runtime"
)

func main() {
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
	if len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h") {
		_, err := fmt.Fprintln(w, "Usage: readystack scan | readystack diff BEFORE.json AFTER.json | readystack migrate WINDOWS.json MAC.json | readystack plan REPO_ROOT OUTPUT.json | readystack review PLAN.json")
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
