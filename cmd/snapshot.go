package cmd

import (
	"context"
	"fmt"

	"github.com/desart/desart/internal/providers"
	"github.com/desart/desart/internal/registry"
	"github.com/desart/desart/internal/snapshot"
	"github.com/spf13/cobra"
)

var snapshotCmd = &cobra.Command{
	Use:   "snapshot",
	Short: "Capture your current development environment",
	Long:  "Creates a snapshot of your development environment and saves it to a YAML file.",
	RunE:  runSnapshot,
}

func init() {
	snapshotCmd.Flags().StringP("output", "o", "desart.yaml", "Output file for the snapshot")
}

func runSnapshot(cmd *cobra.Command, args []string) error {
	output, _ := cmd.Flags().GetString("output")

	logger.Info("Creating snapshot", "output", output)

	reg := registry.NewRegistry()
	// reg.Register(providers.NewDockerProvider())
	reg.Register(providers.NewPythonProvider())
	// reg.Register(providers.NewGitProvider())
	// reg.Register(providers.NewGoProvider())

	engine := snapshot.NewEngine(reg, logger)

	ctx := context.Background()
	snap, err := engine.Create(ctx)
	if err != nil {
		logger.Error("Failed to create snapshot", "error", err)
		return err
	}

	err = snapshot.SaveToFile(snap, output)
	if err != nil {
		logger.Error("Failed to save snapshot", "error", err)
		return err
	}

	fmt.Printf("Snapshot saved to %s\n", output)
	fmt.Printf("OS: %s/%s\n", snap.System.OS, snap.System.Arch)
	fmt.Printf("Shell: %s\n", snap.System.Shell)
	fmt.Printf("Languages: %d\n", len(snap.Languages))
	fmt.Printf("Tools: %d\n", len(snap.Tools))

	return nil
}
