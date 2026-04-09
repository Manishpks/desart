package providers

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/desart/desart/pkg/models"
)

type PythonProvider struct{}

func NewPythonProvider() *PythonProvider {
	return &PythonProvider{}
}

func (p *PythonProvider) Name() string {
	return "python"
}

func (p *PythonProvider) Snapshot(ctx context.Context) (any, error) {
	cmd := exec.CommandContext(ctx, "python3", "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		cmd = exec.CommandContext(ctx, "python", "--version")
		output, err = cmd.CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("python not installed")
		}
	}

	version := strings.TrimSpace(string(output))
	version = strings.Replace(version, "Python ", "", 1)

	cmd = exec.CommandContext(ctx, "pip", "list", "--format=json")
	_, err = cmd.CombinedOutput()
	if err != nil {
		return map[string]models.Language{
			"python": {
				Version:        version,
				PackageManager: "pip",
				Packages:       []string{},
			},
		}, nil
	}

	// TODO: Parse JSON and extract package names
	// we'll skip package list for now
	packages := []string{}

	return map[string]models.Language{
		"python": {
			Version:        version,
			PackageManager: "pip",
			Packages:       packages,
		},
	}, nil
}

func (p *PythonProvider) Restore(ctx context.Context, config any) error {
	langs, ok := config.(map[string]models.Language)
	if !ok {
		_, ok2 := config.(map[string]interface{})
		if ok2 {
			fmt.Printf("Would restore Python (type conversion needed)\n")
			return nil
		}
		return fmt.Errorf("invalid config for python provider")
	}

	if pythonLang, exists := langs["python"]; exists {
		fmt.Printf("Would install Python %s\n", pythonLang.Version)
		// TODO: Implement actual installation logic
	}

	return nil
}

func (p *PythonProvider) Validate(ctx context.Context, config any) error {
	langs, ok := config.(map[string]models.Language)
	if !ok {
		_, ok2 := config.(map[string]interface{})
		if ok2 {
			cmd := exec.CommandContext(ctx, "python3", "--version")
			_, err := cmd.CombinedOutput()
			if err != nil {
				cmd = exec.CommandContext(ctx, "python", "--version")
				_, err = cmd.CombinedOutput()
				if err != nil {
					return fmt.Errorf("python is not installed on this system")
				}
			}
			return nil
		}
		return fmt.Errorf("invalid config for python provider")
	}

	if pythonLang, exists := langs["python"]; exists {
		cmd := exec.CommandContext(ctx, "python3", "--version")
		output, err := cmd.CombinedOutput()
		if err != nil {
			cmd = exec.CommandContext(ctx, "python", "--version")
			output, err = cmd.CombinedOutput()
			if err != nil {
				return fmt.Errorf("python is not installed on this system")
			}
		}

		version := strings.TrimSpace(string(output))
		version = strings.Replace(version, "Python ", "", 1)

		if version != pythonLang.Version {
			fmt.Printf("Warning: Expected Python %s, found %s\n", pythonLang.Version, version)
		}
	}

	return nil
}
