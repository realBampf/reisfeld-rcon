//go:build !linux

package rewards

import (
	"context"
	"errors"
)

func Lock(ctx context.Context, path string) (func(), error) {
	return nil, errors.New("reward worker requires the Linux container runtime")
}
