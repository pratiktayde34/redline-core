package docker

import (
	"context"
	"fmt"

	"github.com/docker/docker/client"
)

type Engine struct {
	cli *client.Client
}

func NewEngine() (*Engine, error) {
	// Negotiate API version automatically from the host daemon
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to initialize docker client: %w", err)
	}
	return &Engine{cli: cli}, nil
}

func (e *Engine) Ping(ctx context.Context) error {
	_, err := e.cli.Ping(ctx)
	return err
}
