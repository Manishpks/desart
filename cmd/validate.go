package cmd

import (
	"context"
	"fmt"

	"github.com/desart/desart/internal/providers"
	"github.com/desart/desart/internal/registry"
	"github.com/desart/desart/internal/restore"
	"github.com/desart/desart/internal/snapshot"
	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate <snapshot-file>",
	Short: "Validate a snapshot for compatibility",
	Long:  "Checks whether the snapshot is compatible with the current machine.",
	Args:  cobra.ExactArgs(1),
	RunE:  runValidate,
}

func runValidate(cmd *cobra.Command, args []string) error {
	snapshotFile := args[0]

	logger.Info("Validating snapshot", "file", snapshotFile)

	// Load snapshot
	snap, err := snapshot.LoadFromFile(snapshotFile)
	if err != nil {
		logger.Error("Failed to load snapshot", "error", err)
		return err
	}

	fmt.Printf("Validating snapshot:\n")
	fmt.Printf("  OS: %s/%s\n", snap.System.OS, snap.System.Arch)
	fmt.Printf("  Shell: %s\n", snap.System.Shell)
	fmt.Println()

	// Create registry and register providers
	reg := registry.NewRegistry()
	reg.Register(providers.NewDockerProvider())
	reg.Register(providers.NewPythonProvider())
	reg.Register(providers.NewGitProvider())
	reg.Register(providers.NewGoProvider())

	// Create restore engine
	engine := restore.NewEngine(reg, logger)

	ctx := context.Background()

	// Plan (which validates)
	actions, err := engine.Plan(ctx, snap)
	if err != nil {
		logger.Error("Validation failed", "error", err)
		return err
	}

	validCount := 0
	warningCount := 0

	for _, action := range actions {
		fmt.Println(action.Message)
		runes := []rune(action.Message)
		if len(runes) > 0 && runes[0] == '✓' {
			validCount++
		} else {
			warningCount++
		}
	}

	fmt.Println()
	fmt.Printf("✓ Validation complete: %d valid, %d warnings\n", validCount, warningCount)

	if warningCount > 0 {
		return fmt.Errorf("validation has warnings")
	}

	return nil
}
