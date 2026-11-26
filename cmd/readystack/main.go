package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"github.com/MaiN25/ReadyStack/internal/inventory"
	"github.com/MaiN25/ReadyStack/internal/peer"
	"github.com/MaiN25/ReadyStack/internal/planning"
	"github.com/MaiN25/ReadyStack/internal/transfer"
	"golang.org/x/term"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func main() {
	if len(os.Args) > 1 && disabledTransfer(os.Args[1]) {
		fmt.Fprintln(os.Stderr, "readystack: file transfer is disabled pending security review and encrypted storage")
		os.Exit(1)
	}
	if len(os.Args) > 1 && (os.Args[1] == "receive-file" || os.Args[1] == "send-file") {
		if err := peerCommand(os.Args[1:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "readystack:", err)
			os.Exit(1)
		}
		return
	}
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

func password(prompt string, w io.Writer) ([]byte, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return nil, fmt.Errorf("password entry requires an interactive terminal")
	}
	fmt.Fprint(w, prompt)
	p, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(w)
	if err != nil {
		return nil, err
	}
	if len(p) < 12 || len(p) > 1024 {
		return nil, fmt.Errorf("password must be 12 to 1024 bytes")
	}
	return p, nil
}
func peerCommand(args []string, w io.Writer) error {
	if args[0] == "receive-file" {
		if len(args) != 3 {
			return fmt.Errorf("usage: readystack receive-file LISTEN_ADDRESS DESTINATION")
		}
		p, err := password("Choose a transfer password (12+ characters): ", w)
		if err != nil {
			return err
		}
		defer func() {
			for i := range p {
				p[i] = 0
			}
		}()
		confirm, err := password("Repeat password: ", w)
		if err != nil {
			return err
		}
		same := subtle.ConstantTimeCompare(p, confirm) == 1
		for i := range confirm {
			confirm[i] = 0
		}
		if !same {
			return fmt.Errorf("passwords do not match")
		}
		cert, fingerprint, err := peer.Certificate()
		if err != nil {
			return err
		}
		listener, err := net.Listen("tcp", args[1])
		if err != nil {
			return err
		}
		defer listener.Close()
		fmt.Fprintf(w, "Listening on %s\nReceiver fingerprint (share separately and verify all 64 characters):\n%s\nWaiting for one connection.\n", listener.Addr(), fingerprint)
		c, err := listener.Accept()
		if err != nil {
			return err
		}
		if err = peer.Receive(c, cert, p, args[2]); err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, "Received and verified the file. It is stored unencrypted at the destination.")
		return err
	}
	if len(args) != 4 {
		return fmt.Errorf("usage: readystack send-file ADDRESS FINGERPRINT SOURCE")
	}
	p, err := password("Transfer password: ", w)
	if err != nil {
		return err
	}
	defer func() {
		for i := range p {
			p[i] = 0
		}
	}()
	c, err := net.DialTimeout("tcp", args[1], 10*time.Second)
	if err != nil {
		return err
	}
	if err = peer.Send(c, args[2], p, args[3]); err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, "Receiver confirmed the file was received and verified.")
	return err
}
func run(args []string, w io.Writer) error {
	if len(args) > 0 && disabledTransfer(args[0]) {
		return fmt.Errorf("file transfer is disabled pending security review and encrypted storage")
	}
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

func disabledTransfer(command string) bool {
	switch command {
	case "pack-data", "restore-data", "send-file", "receive-file":
		return true
	}
	return false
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
