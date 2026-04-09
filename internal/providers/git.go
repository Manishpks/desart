package providers

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/desart/desart/pkg/models"
)

type GitProvider struct{}

func NewGitProvider() *GitProvider {
	return &GitProvider{}
}

func (p *GitProvider) Name() string {
	return "git"
}

func (p *GitProvider) Snapshot(ctx context.Context) (any, error) {
	cmd := exec.CommandContext(ctx, "git", "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git not installed or not in PATH")
	}

	version := strings.TrimSpace(string(output))
	parts := strings.Split(version, " ")
	if len(parts) >= 3 {
		version = parts[2]
	}

	return []models.Tool{
		{
			Name:    "git",
			Version: version,
		},
	}, nil
}

func (p *GitProvider) Restore(ctx context.Context, config any) error {
	tools, ok := config.([]models.Tool)
	if !ok {
		_, ok2 := config.([]interface{})
		if ok2 {
			fmt.Printf("Would restore Git (type conversion needed)\n")
			return nil
		}
		return fmt.Errorf("invalid config for git provider")
	}

	for _, tool := range tools {
		if tool.Name == "git" {
			fmt.Printf("Would install Git %s\n", tool.Version)
			// TODO: Implement actual installation logic
		}
	}

	return nil
}

func (p *GitProvider) Validate(ctx context.Context, config any) error {
	tools, ok := config.([]models.Tool)
	if !ok {
		_, ok2 := config.([]interface{})
		if ok2 {
			cmd := exec.CommandContext(ctx, "git", "--version")
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("git is not installed on this system")
			}
			return nil
		}
		return fmt.Errorf("invalid config for git provider")
	}

	for _, tool := range tools {
		if tool.Name == "git" {
			cmd := exec.CommandContext(ctx, "git", "--version")
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("git is not installed on this system")
			}
		}
	}

	return nil
}
