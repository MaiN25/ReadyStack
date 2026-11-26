package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/MaiN25/ReadyStack/internal/inventory"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "readystack:", err)
		os.Exit(1)
	}
}
func run(args []string, w io.Writer) error {
	if len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h") {
		_, err := fmt.Fprintln(w, "Usage: readystack scan | readystack diff BEFORE.json AFTER.json\nJSON is written to stdout.")
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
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
	return fmt.Errorf("usage: readystack scan | readystack diff BEFORE.json AFTER.json")
}
func readFile(path string) (inventory.Snapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return inventory.Snapshot{}, err
	}
	defer f.Close()
	return inventory.Read(f)
}
