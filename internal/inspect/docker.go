package inspect

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
)

// Inspector returns docker inspect JSON for the given container ids or names.
type Inspector func(ctx context.Context, ids []string) ([]byte, error)

// DockerInspect runs `docker inspect` for the given ids.
func DockerInspect(ctx context.Context, ids []string) ([]byte, error) {
	if len(ids) == 0 {
		return nil, fmt.Errorf("inspect: no container ids")
	}

	args := append([]string{"inspect"}, ids...)
	cmd := exec.CommandContext(ctx, "docker", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		code := 1
		var ee *exec.ExitError
		switch {
		case errors.As(err, &ee):
			code = ee.ExitCode()
		case isNotFound(err):
			code = 1
		}
		return nil, &Error{
			Err:    fmt.Errorf("docker inspect: %w", err),
			Stdout: string(out),
			Stderr: string(stderr.Bytes()),
			Code:   code,
		}
	}
	return out, nil
}

func isNotFound(err error) bool {
	var execErr *exec.Error
	return errors.As(err, &execErr)
}
