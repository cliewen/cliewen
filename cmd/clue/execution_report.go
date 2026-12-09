package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/cliewen/cliewen/internal/executionreport"
)

func runEvidence(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("evidence assess", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() {
		fmt.Fprintln(errOut, "usage: clue evidence assess --revision <commit> [--report <file>]... [path]")
	}
	if len(args) == 0 || args[0] != "assess" {
		fs.Usage()
		return 2
	}
	revision := fs.String("revision", "", "Git revision to assess")
	var files []string
	fs.Func("report", "runner report file (repeatable)", func(path string) error {
		files = append(files, path)
		return nil
	})
	if err := fs.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *revision == "" || fs.NArg() > 1 {
		fs.Usage()
		return 2
	}
	root := "."
	if fs.NArg() == 1 {
		root = fs.Arg(0)
	}
	reports := make([]io.Reader, 0, len(files))
	for _, path := range files {
		file, err := os.Open(path)
		if err != nil {
			fmt.Fprintln(errOut, "clue evidence:", err)
			return 2
		}
		defer file.Close()
		reports = append(reports, file)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result, err := executionreport.Assess(ctx, root, *revision, reports)
	if err != nil {
		fmt.Fprintln(errOut, "clue evidence:", err)
		return 2
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		fmt.Fprintln(errOut, "clue evidence:", err)
		return 2
	}
	if !result.Passed {
		return 1
	}
	return 0
}
