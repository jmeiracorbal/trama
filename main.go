// Command trama keeps a WireGuard network between servers, driven over SSH.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const usage = "usage: trama <trust|apply|status|ui> [-config ~/.trama/trama.yml] [-dry-run] [-listen 127.0.0.1:8787]"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "trama:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	command := args[0]
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	path := flags.String("config", "", "inventory file (default ~/.trama/trama.yml)")
	var dryRun bool
	if command == "apply" {
		flags.BoolVar(&dryRun, "dry-run", false, "show the changes without making them")
	}
	if command != "trust" && command != "apply" && command != "status" && command != "ui" {
		return errors.New(usage)
	}
	var listen string
	if command == "ui" {
		flags.StringVar(&listen, "listen", "127.0.0.1:8787", "loopback address of the web view")
	}
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return errors.New(usage)
	}
	if *path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		*path = filepath.Join(home, ".trama", "trama.yml")
	}
	config, err := LoadConfig(*path)
	if err != nil {
		return err
	}
	if command == "ui" {
		return ServeUI(*path, listen, SSH, os.Stdout)
	}
	if command == "trust" {
		return Trust(config, interactiveSSH, os.Stdout)
	}
	if command == "status" {
		return Status(config, SSH, time.Now(), os.Stdout)
	}
	return Apply(config, SSH, dryRun, os.Stdout)
}
