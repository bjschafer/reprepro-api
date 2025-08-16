package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
)

const repreproBinary = "reprepro"

type Reprepro struct {
	Path string
	sync.Mutex
}

func (r *Reprepro) IncludeDeb(ctx context.Context, dist, filePath string) (string, string, error) {
	if _, err := os.Stat(filePath); errors.Is(err, os.ErrNotExist) {
		return "", "", fmt.Errorf("unable to find file at %s", filePath)
	}

	cmd := exec.CommandContext(ctx, repreproBinary, "--ignore=extension", "includedeb", dist, filePath)
	cmd.Env = append(os.Environ(), "REPREPRO_BASE_DIR="+r.Path)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	r.Lock()
	defer r.Unlock()

	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// ListCodenames queries reprepro for the available distribution codenames.
func (r *Reprepro) ListCodenames(ctx context.Context) ([]string, error) {
	cmd := exec.CommandContext(ctx, repreproBinary, "_listcodenames")
	cmd.Env = append(os.Environ(), "REPREPRO_BASE_DIR="+r.Path)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	r.Lock()
	defer r.Unlock()

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("reprepro _listcodenames failed: %v; stderr: %s", err, stderr.String())
	}

	out := strings.TrimSpace(stdout.String())
	if out == "" {
		return []string{}, nil
	}

	lines := strings.Split(out, "\n")
	results := make([]string, len(lines))
	for i, l := range lines {
		l = strings.TrimSpace(l)
		if l != "" {
			results[i] = l
		}
	}
	return results, nil
}
