// Command proc-resurrector is the daemon that snapshots deletable process artifacts.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/proc-resurrector/proc-resurrector/internal/version"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("proc-resurrector", flag.ContinueOnError)
	showVersion := fs.Bool("version", false, "print version information and exit")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *showVersion {
		fmt.Println(version.Get().String())
		return nil
	}
	return fmt.Errorf("not implemented yet (Phase 8): only --version is supported in v0.1 Phase 1")
}
