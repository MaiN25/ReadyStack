//go:build pairinglab

// pairing-lab is an experimental pairing check, not a file transfer tool.
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/MaiN25/ReadyStack/internal/pairing"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "pairing-lab:", err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) != 2 || (args[0] != "start" && args[0] != "join") {
		return fmt.Errorf("usage: pairing-lab start|join wss://YOUR-RENDEZVOUS-SERVER/PATH")
	}
	fmt.Println("Experimental pairing only. No files or credentials are sent.\nBoth computers connect to the rendezvous service you supplied; its operator can see connection metadata. Do not use real migration data.")
	in := bufio.NewReader(os.Stdin)
	confirm := func(verifier string) bool {
		fmt.Printf("\nVerification value: %s\nCompare the ENTIRE value on both devices. Type yes only if they match: ", verifier)
		line, err := in.ReadString('\n')
		return err == nil && strings.TrimSpace(strings.ToLower(line)) == "yes"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if args[0] == "start" {
		code, status, err := pairing.Start(ctx, args[1], confirm)
		if err != nil {
			return err
		}
		fmt.Printf("\nEnter this one-time code on the other computer:\n%s\n", code)
		select {
		case result := <-status:
			if !result.OK {
				return fmt.Errorf("pairing failed: %v", result.Error)
			}
		case <-ctx.Done():
			return fmt.Errorf("pairing expired")
		}
	} else {
		fmt.Print("Enter pairing code: ")
		code, err := in.ReadString('\n')
		if err != nil {
			return err
		}
		if err = pairing.Join(ctx, args[1], strings.TrimSpace(code), confirm); err != nil {
			return err
		}
	}
	fmt.Println("Pairing check completed. This does not install, migrate, or transfer user files.")
	return nil
}
