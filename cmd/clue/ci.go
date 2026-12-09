package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/cliewen/cliewen/internal/ciinspection"
)

func runCI(args []string, out, errOut io.Writer, transport http.RoundTripper) int {
	fs := flag.NewFlagSet("ci inspect", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() {
		fmt.Fprintln(errOut, "usage: clue ci inspect --repo <owner/repository> [--branch <name>] {--check <name> | --check-app <name=id>}...")
		fs.PrintDefaults()
	}
	var target ciinspection.Target
	fs.StringVar(&target.Repository, "repo", "", "GitHub repository (owner/name)")
	fs.StringVar(&target.Branch, "branch", "", "branch to inspect (defaults to the repository's default branch)")
	var expected []ciinspection.Check
	fs.Func("check", "expected status-check name (repeatable)", func(name string) error {
		expected = append(expected, ciinspection.Check{Context: name})
		return nil
	})
	fs.Func("check-app", "expected status-check name and GitHub App ID as name=id (repeatable)", func(value string) error {
		separator := strings.LastIndexByte(value, '=')
		if separator <= 0 {
			return fmt.Errorf("select a check as name=positive-app-id")
		}
		app, err := strconv.ParseInt(value[separator+1:], 10, 64)
		if err != nil || app <= 0 {
			return fmt.Errorf("select a check as name=positive-app-id")
		}
		expected = append(expected, ciinspection.Check{Context: value[:separator], AppID: &app})
		return nil
	})
	if len(args) == 0 || args[0] != "inspect" {
		fs.Usage()
		return 2
	}
	if err := fs.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fs.Usage()
		return 2
	}
	token := strings.TrimSpace(os.Getenv("GH_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	}
	result, err := ciinspection.InspectGitHub(context.Background(), transport, token, target, expected)
	if err != nil {
		fmt.Fprintln(errOut, "clue ci:", err)
		return 2
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		fmt.Fprintln(errOut, "clue ci:", err)
		return 2
	}
	return 0
}
