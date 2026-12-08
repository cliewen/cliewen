package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/cliewen/cliewen/internal/docscheck"
	"github.com/cliewen/cliewen/internal/setupconfig"
)

const docsUsage = "usage: clue docs settings [path] | clue docs check [--mermaid-package <directory>] [path]"

func runDocs(args []string, out, errOut io.Writer) int {
	if len(args) == 0 || (args[0] != "settings" && args[0] != "check") {
		fmt.Fprintln(errOut, docsUsage)
		return 2
	}
	mode := args[0]
	fs := flag.NewFlagSet("docs "+mode, flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() {
		fmt.Fprintln(errOut, docsUsage)
		fs.PrintDefaults()
	}
	mermaidPackage := ""
	if mode == "check" {
		fs.StringVar(&mermaidPackage, "mermaid-package", "", "explicitly trusted Mermaid package directory (requires Mermaid "+docscheck.MermaidVersion+" and adjacent jsdom "+docscheck.DOMVersion+")")
	}
	if err := fs.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() > 1 {
		fs.Usage()
		return 2
	}
	root := "."
	if fs.NArg() == 1 {
		root = fs.Arg(0)
	}
	settings, err := setupconfig.Load(root)
	if err != nil {
		fmt.Fprintln(errOut, "clue docs:", err)
		return 2
	}
	var result any
	exit := 0
	if mode == "settings" {
		result = struct {
			Checks       setupconfig.DocumentationChecks `json:"documentationChecks"`
			Features     setupconfig.Features            `json:"features"`
			Writing      setupconfig.Writing             `json:"writing"`
			ReleaseNotes setupconfig.ReleaseNotes        `json:"releaseNotes"`
		}{settings.DocumentationChecks, settings.Features, settings.Writing, settings.ReleaseNotes}
	} else {
		report, err := docscheck.Check(context.Background(), root, settings.DocumentationChecks, docscheck.NodeMermaid(mermaidPackage))
		if err != nil {
			fmt.Fprintln(errOut, "clue docs:", err)
			return 2
		}
		result = report
		if report.Failed() {
			exit = 1
		}
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		fmt.Fprintln(errOut, "clue docs:", err)
		return 2
	}
	return exit
}
