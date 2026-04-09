package providers

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/desart/desart/pkg/models"
)

type DockerProvider struct{}

func NewDockerProvider() *DockerProvider {
	return &DockerProvider{}
}

func (p *DockerProvider) Name() string {
	return "docker"
}

func (p *DockerProvider) Snapshot(ctx context.Context) (any, error) {
	cmd := exec.CommandContext(ctx, "docker", "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("docker not installed or not in PATH")
	}

	version := strings.TrimSpace(string(output))
	parts := strings.Split(version, " ")
	if len(parts) >= 3 {
		version = parts[2]
		version = strings.TrimSuffix(version, ",")
	}

	return []models.Tool{
		{
			Name:    "docker",
			Version: version,
		},
	}, nil
}

func (p *DockerProvider) Restore(ctx context.Context, config any) error {
	tools, ok := config.([]models.Tool)
	if !ok {
		return fmt.Errorf("invalid config for docker provider")
	}

	for _, tool := range tools {
		if tool.Name == "docker" {
			fmt.Printf("Would install Docker %s\n", tool.Version)
			// TODO: Implement actual installation logic
		}
	}

	return nil
}

func (p *DockerProvider) Validate(ctx context.Context, config any) error {
	tools, ok := config.([]models.Tool)
	if !ok {
		return fmt.Errorf("invalid config for docker provider")
	}

	for _, tool := range tools {
		if tool.Name == "docker" {
			cmd := exec.CommandContext(ctx, "docker", "--version")
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("docker is not installed on this system")
			}
		}
	}

	return nil
}
