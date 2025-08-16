package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
)

const repreproBinary = "reprepro"

type Reprepro struct {
	Path string
	sync.Mutex
}

func (r *Reprepro) IncludeDeb(ctx context.Context, dist, filePath string) error {
	if _, err := os.Stat(filePath); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("unable to find file at %s", filePath)
	}

	cmd := exec.CommandContext(ctx, repreproBinary, "includedeb", dist, filePath)
	cmd.Env = append(os.Environ(), "REPREPRO_BASE_DIR="+r.Path)

	r.Lock()
	defer r.Unlock()

	return cmd.Run()
}
