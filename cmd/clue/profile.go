package main

import (
	"fmt"
	"io"
	"os"

	"github.com/cliewen/cliewen/internal/acceptpolicy"
	"github.com/cliewen/cliewen/internal/ledger"
	"github.com/cliewen/cliewen/internal/setupconfig"
)

func runProfile(args []string, out, errs io.Writer) int {
	apply := len(args) > 0 && args[0] == "--apply"
	if apply {
		args = args[1:]
	}
	if len(args) < 1 || len(args) > 2 || !setupconfig.ValidProfile(args[0]) {
		fmt.Fprintln(errs, "usage: clue profile [--apply] solo|team [path]")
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
	config, err := setupconfig.Load(root)
	if err != nil {
		fmt.Fprintf(errs, "clue profile: %v\n", err)
		return 1
	}
	if apply {
		changed, err := setupconfig.SaveProfile(root, profile)
		if err != nil {
			fmt.Fprintf(errs, "clue profile: %v\n", err)
			return 1
		}
		if changed {
			fmt.Fprintf(out, "Saved profile %s in %s\n", profile, setupconfig.Path)
		} else {
			fmt.Fprintf(out, "Profile %s is already saved\n", profile)
		}
		return 0
	}
	fmt.Fprintf(out, "Setup preview for %s\n", profile)
	if config.Profile == "" {
		fmt.Fprintln(out, "Saved profile: none")
	} else {
		fmt.Fprintf(out, "Saved profile: %s\n", config.Profile)
	}
	origin := "default"
	if declared {
		origin = "repository policy"
	}
	fmt.Fprintf(out, "Current acceptance: %s on %s (%s)\n", policy.Mode, policy.Branch, origin)
	switch {
	case config.Profile == profile:
		fmt.Fprintf(out, "Applying %s leaves %s unchanged.\n", profile, setupconfig.Path)
	case config.Present:
		fmt.Fprintf(out, "Applying %s updates %s.\n", profile, setupconfig.Path)
	default:
		fmt.Fprintf(out, "Applying %s creates %s.\n", profile, setupconfig.Path)
	}
	coordination := ids.Coordination()
	fmt.Fprintf(out, "Current identity allocation: %s", coordination.Mode)
	if coordination.Remote != "" {
		fmt.Fprintf(out, " via %s", coordination.Remote)
	}
	fmt.Fprintln(out)
	recommended := acceptpolicy.Local
	if profile == "team" {
		recommended = acceptpolicy.PR
	}
	if recommended == policy.Mode {
		fmt.Fprintf(out, "The %s acceptance recommendation matches the current mode.\n", recommended)
	} else {
		fmt.Fprintf(out, "Recommendation: consider %s acceptance instead of %s. This is a separate policy decision.\n", recommended, policy.Mode)
	}
	if coordination.Mode == "local" {
		if profile == "team" {
			fmt.Fprintln(out, "Recommendation: coordinate identity allocation before writers allocate IDs in parallel. Git coordination requires a shared remote.")
		} else {
			fmt.Fprintln(out, "Recommendation: local allocation fits one writer at a time.")
		}
	}
	fmt.Fprintln(out, "Use --apply to save the profile. Choose acceptance separately through its current workflow and enable shared allocation with clue id coordinate.")
	return 0
}
