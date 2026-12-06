package main

import (
	"fmt"
	"io"
	"os"

	"github.com/cliewen/cliewen/internal/acceptpolicy"
	"github.com/cliewen/cliewen/internal/ledger"
)

func runProfile(args []string, out, errs io.Writer) int {
	if len(args) < 1 || len(args) > 2 || (args[0] != "solo" && args[0] != "team") {
		fmt.Fprintln(errs, "usage: clue profile solo|team [path]")
		return 2
	}
	profile := args[0]
	root := "."
	if len(args) == 2 {
		root = args[1]
	}
	info, err := os.Stat(root)
	if err != nil {
		fmt.Fprintf(errs, "clue profile: %v\n", err)
		return 1
	}
	if !info.IsDir() {
		fmt.Fprintf(errs, "clue profile: %q is not a directory\n", root)
		return 1
	}
	policy, declared, err := acceptpolicy.Load(root)
	if err != nil {
		fmt.Fprintf(errs, "clue profile: %v\n", err)
		return 1
	}
	ids, err := ledger.Load(root)
	if err != nil {
		fmt.Fprintf(errs, "clue profile: %v\n", err)
		return 1
	}
	fmt.Fprintf(out, "Setup preview for %s\n", profile)
	origin := "default"
	if declared {
		origin = "repository policy"
	}
	fmt.Fprintf(out, "Current acceptance: %s on %s (%s)\n", policy.Mode, policy.Branch, origin)
	coordination := ids.Coordination()
	fmt.Fprintf(out, "Current identity allocation: %s\n", coordination.Mode)
	if profile == "team" {
		fmt.Fprintln(out, "Recommendation: consider PR acceptance if the team needs a protected review boundary.")
		if coordination.Mode == "local" {
			fmt.Fprintln(out, "Recommendation: coordinate identity allocation before writers allocate IDs in parallel.")
		}
	} else {
		fmt.Fprintln(out, "Recommendation: local acceptance fits a maintainer who integrates locally.")
		if coordination.Mode == "local" {
			fmt.Fprintln(out, "Recommendation: local allocation fits one writer at a time.")
		}
	}
	fmt.Fprintln(out, "This preview makes no changes. Change an adopted acceptance policy through its current workflow.")
	return 0
}
