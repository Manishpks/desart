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

var restoreCmd = &cobra.Command{
	Use:   "restore <snapshot-file>",
	Short: "Restore environment from a snapshot",
	Long:  "Restores your development environment from a previously saved snapshot.",
	Args:  cobra.ExactArgs(1),
	RunE:  runRestore,
}

func init() {
	restoreCmd.Flags().BoolP("dry-run", "d", false, "Show what would be restored without applying changes")
}

func runRestore(cmd *cobra.Command, args []string) error {
	snapshotFile := args[0]
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	logger.Info("Loading snapshot", "file", snapshotFile)

	// Load snapshot
	snap, err := snapshot.LoadFromFile(snapshotFile)
	if err != nil {
		logger.Error("Failed to load snapshot", "error", err)
		return err
	}

	fmt.Printf("Loaded snapshot:\n")
	fmt.Printf("  Version: %d\n", snap.Version)
	fmt.Printf("  OS: %s/%s\n", snap.System.OS, snap.System.Arch)
	fmt.Printf("  Shell: %s\n", snap.System.Shell)

	// Create registry and register providers
	reg := registry.NewRegistry()
	reg.Register(providers.NewDockerProvider())
	reg.Register(providers.NewPythonProvider())
	reg.Register(providers.NewGitProvider())
	reg.Register(providers.NewGoProvider())

	// Create restore engine
	engine := restore.NewEngine(reg, logger)

	ctx := context.Background()

	if dryRun {
		fmt.Println("\n--- DRY RUN (no changes will be applied) ---\n")

		actions, err := engine.Plan(ctx, snap)
		if err != nil {
			logger.Error("Failed to plan restore", "error", err)
			return err
		}

		for _, action := range actions {
			fmt.Printf("%s [%s]\n", action.Message, action.Provider)
		}

		fmt.Println("\n✓ Restore plan completed (no changes applied)")
		return nil
	}

	// Apply restore
	err = engine.Apply(ctx, snap)
	if err != nil {
		logger.Error("Failed to restore environment", "error", err)
		return err
	}

	fmt.Println("✓ Environment restored successfully")
	return nil
}
