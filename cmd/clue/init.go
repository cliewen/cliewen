package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/cliewen/cliewen/internal/scaffold"
	"github.com/cliewen/cliewen/internal/setupconfig"
)

// runInit materializes the Cliewen convention into a repository
// (CAP-001): docs taxonomy, AGENTS.md, skills, CI workflow template.
// Idempotent: existing files are reported and skipped, README index
// blocks are regenerated, and an existing .gitattributes has the ledger's
// union-merge rule appended if it lacks it. A symlinked directory below the root is
// a tree shared across checkouts: init writes nothing through it and
// reports it as linked.
func runInit(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	acceptance := fs.String("acceptance", "", "initial acceptance: local (default) or pr; existing policy is never overwritten")
	_ = fs.Parse(args)
	root := "."
	if fs.NArg() > 0 {
		root = fs.Arg(0)
	}
	if _, err := setupconfig.Load(root); err != nil {
		fmt.Fprintf(errOut, "clue init: %v\n", err)
		return 1
	}
	rep, err := scaffold.RunWithAcceptance(root, *acceptance)
	if err != nil {
		fmt.Fprintf(errOut, "clue init: %v\n", err)
		return 1
	}
	for _, p := range rep.Created {
		fmt.Fprintf(out, "created  %s\n", p)
	}
	for _, p := range rep.Skipped {
		fmt.Fprintf(out, "exists   %s (skipped — never overwritten)\n", p)
	}
	for _, p := range rep.Amended {
		fmt.Fprintf(out, "amended  %s (appended the one missing line — nothing else changed)\n", p)
	}
	for _, p := range rep.Linked {
		fmt.Fprintf(out, "linked   %s (symlink — mirror skipped, nothing written through it)\n", p)
	}
	for _, p := range rep.Indexed {
		fmt.Fprintf(out, "indexed  %s\n", p)
	}
	for _, p := range rep.MissingReadmes {
		fmt.Fprintf(out, "missing  %s (folder has no README — `clue validate` requires one; init does not invent it)\n", p)
	}
	fmt.Fprintf(out, "clue init: %d created, %d skipped, %d amended, %d linked, %d index block(s) regenerated\n", len(rep.Created), len(rep.Skipped), len(rep.Amended), len(rep.Linked), len(rep.Indexed))
	if len(rep.Created) > 0 {
		fmt.Fprintln(out, "next: replace the marked vision, architecture, and design bootstraps with repository truth, then run `clue validate`")
		fmt.Fprintln(out, "(docs/use-cases/ is optional and may stay empty — a use case is written only when it explains something the capabilities do not)")
		fmt.Fprintln(out, "(a docs/ tree that predates init may need adoption first — see the clue-extract skill)")
	}
	return 0
}
