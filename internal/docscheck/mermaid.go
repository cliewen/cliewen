package docscheck

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const MermaidVersion = "11.16.0"
const DOMVersion = "26.1.0"

//go:embed mermaid.mjs
var mermaidScript string

// NodeMermaid uses explicitly provisioned packages. The checker never loads a
// parser from repository configuration or downloads dependencies during a run.
func NodeMermaid(packageDir string) ParseDiagram {
	if packageDir == "" {
		return nil
	}
	return func(ctx context.Context, diagram []byte) (string, error) {
		absolute, err := filepath.Abs(packageDir)
		if err != nil {
			return "", err
		}
		cmd := exec.CommandContext(ctx, "node", "--input-type=module", "-e", mermaidScript, "--", absolute, MermaidVersion, DOMVersion)
		cmd.WaitDelay = time.Second
		cmd.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool {
			key, _, _ := strings.Cut(entry, "=")
			return strings.EqualFold(key, "NODE_OPTIONS") || strings.EqualFold(key, "NODE_PATH")
		})
		cmd.Stdin = bytes.NewReader(diagram)
		raw, err := cmd.Output()
		if ctx.Err() != nil {
			return "", fmt.Errorf("parser timed out")
		}
		if err != nil {
			return "", fmt.Errorf("could not run Node Mermaid parser: %w", err)
		}
		var reply struct {
			Status  string `json:"status"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(raw, &reply); err != nil {
			return "", fmt.Errorf("could not read Mermaid parser response")
		}
		switch reply.Status {
		case "valid":
			return "", nil
		case "invalid":
			if strings.TrimSpace(reply.Message) != "" {
				return reply.Message, nil
			}
		case "incomplete":
			if strings.TrimSpace(reply.Message) != "" {
				return "", fmt.Errorf("%s", reply.Message)
			}
		}
		return "", fmt.Errorf("unexpected Mermaid parser response")
	}
}

func checkMermaid(ctx context.Context, report *Report, docs []document, parse ParseDiagram) {
	const maxDiagramBytes = 256 << 10
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	for _, doc := range docs {
		for i, diagram := range doc.diagrams {
			if parse == nil {
				report.Mermaid.add(doc.name, "incomplete", "provide --mermaid-package for selected Mermaid diagrams")
				return
			}
			if ctx.Err() != nil {
				report.Mermaid.add(doc.name, "incomplete", "Mermaid check exceeded its total time budget")
				return
			}
			label := fmt.Sprintf("Mermaid block %d: ", i+1)
			if len(diagram) > maxDiagramBytes {
				report.Mermaid.add(doc.name, "incomplete", label+"diagram exceeds the size limit")
				continue
			}
			attempt, done := context.WithTimeout(ctx, 5*time.Second)
			finding, err := parse(attempt, diagram)
			done()
			if err != nil {
				report.Mermaid.add(doc.name, "incomplete", label+err.Error())
				continue
			}
			report.MermaidVersion = MermaidVersion
			report.Mermaid.Checked++
			if finding != "" {
				report.Mermaid.add(doc.name, "finding", label+finding)
			}
		}
	}
}
