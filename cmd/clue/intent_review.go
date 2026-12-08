package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/cliewen/cliewen/internal/intentreview"
)

const intentReviewUsage = "usage: clue intent-review prepare|check [--base <ref>] [--proposal <ref> | --candidate <ref>] [--context <path>]... [repository]"

func runIntentReview(args []string, in io.Reader, out, errOut io.Writer) int {
	if len(args) == 0 || (args[0] != "prepare" && args[0] != "check") {
		fmt.Fprintln(errOut, intentReviewUsage)
		return 2
	}
	mode := args[0]
	fs := flag.NewFlagSet("intent-review "+mode, flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() {
		fmt.Fprintln(errOut, intentReviewUsage)
		fs.PrintDefaults()
		fmt.Fprintln(errOut, "prepare writes a review packet to stdout. check reads a JSON review result from stdin.")
	}
	var opts intentreview.Options
	fs.StringVar(&opts.Base, "base", "main", "accepted base branch or commit")
	proposal := fs.String("proposal", "", "committed proposal branch or commit (default HEAD)")
	candidate := fs.String("candidate", "", "review an implemented change at this branch or commit")
	fs.Func("context", "additional Markdown file from the accepted base (repeatable)", func(value string) error {
		opts.Context = append(opts.Context, value)
		return nil
	})
	if err := fs.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(errOut, intentReviewUsage)
		return 2
	}
	var selectedProposal, selectedCandidate bool
	fs.Visit(func(f *flag.Flag) {
		selectedProposal = selectedProposal || f.Name == "proposal"
		selectedCandidate = selectedCandidate || f.Name == "candidate"
	})
	if (selectedProposal && selectedCandidate) || (selectedProposal && *proposal == "") || (selectedCandidate && *candidate == "") {
		fmt.Fprintln(errOut, "clue intent-review: select one nonempty proposal or candidate ref")
		return 2
	}
	opts.Candidate = "HEAD"
	if selectedProposal {
		opts.Candidate = *proposal
	}
	if selectedCandidate {
		opts.Candidate, opts.ReviewCandidate = *candidate, true
	}
	opts.Root = "."
	if fs.NArg() == 1 {
		opts.Root = fs.Arg(0)
	}

	packet, err := intentreview.Prepare(opts)
	if err != nil {
		fmt.Fprintln(errOut, "clue intent-review:", err)
		return 1
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if mode == "prepare" {
		if err := encoder.Encode(packet); err != nil {
			fmt.Fprintln(errOut, "clue intent-review:", err)
			return 1
		}
		return 0
	}
	result, err := intentreview.Check(in, packet.ResultTemplate)
	if err != nil {
		fmt.Fprintln(errOut, "clue intent-review:", err)
		return 1
	}
	if err := encoder.Encode(result); err != nil {
		fmt.Fprintln(errOut, "clue intent-review:", err)
		return 1
	}
	if result.Status == "incomplete" {
		fmt.Fprintln(errOut, "clue intent-review: assessment is incomplete; see the result limitations")
		return 1
	}
	return 0
}
