package providers

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/desart/desart/pkg/models"
)

type GoProvider struct{}

func NewGoProvider() *GoProvider {
	return &GoProvider{}
}

func (p *GoProvider) Name() string {
	return "go"
}

func (p *GoProvider) Snapshot(ctx context.Context) (any, error) {
	cmd := exec.CommandContext(ctx, "go", "version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("go not installed or not in PATH")
	}

	version := strings.TrimSpace(string(output))
	parts := strings.Split(version, " ")
	if len(parts) >= 3 {
		version = parts[2]
		version = strings.TrimPrefix(version, "go")
	}

	return map[string]models.Language{
		"go": {
			Version: version,
		},
	}, nil
}

func (p *GoProvider) Restore(ctx context.Context, config any) error {
	langs, ok := config.(map[string]models.Language)
	if !ok {
		_, ok2 := config.(map[string]interface{})
		if ok2 {
			fmt.Printf("Would restore Go (type conversion needed)\n")
			return nil
		}
		return fmt.Errorf("invalid config for go provider")
	}

	if goLang, exists := langs["go"]; exists {
		fmt.Printf("Would install Go %s\n", goLang.Version)
		// TODO: Implement actual installation logic
	}

	return nil
}

func (p *GoProvider) Validate(ctx context.Context, config any) error {
	langs, ok := config.(map[string]models.Language)
	if !ok {
		_, ok2 := config.(map[string]interface{})
		if ok2 {
			cmd := exec.CommandContext(ctx, "go", "version")
			_, err := cmd.CombinedOutput()
			if err != nil {
				return fmt.Errorf("go is not installed on this system")
			}
			return nil
		}
		return fmt.Errorf("invalid config for go provider")
	}

	if goLang, exists := langs["go"]; exists {
		cmd := exec.CommandContext(ctx, "go", "version")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("go is not installed on this system")
		}

		version := strings.TrimSpace(string(output))
		parts := strings.Split(version, " ")
		if len(parts) >= 3 {
			version = parts[2]
			version = strings.TrimPrefix(version, "go")
		}

		if version != goLang.Version {
			fmt.Printf("Warning: Expected Go %s, found %s\n", goLang.Version, version)
		}
	}

	return nil
}
