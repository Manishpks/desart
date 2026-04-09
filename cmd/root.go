package cmd

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

var logger *slog.Logger

var rootCmd = &cobra.Command{
	Use:   "desart",
	Short: "Snapshot your dev setup. Restore anywhere.",
	Long: `desart is an open-source developer environment snapshot and restore CLI tool.

It helps you capture your local development environment configuration and recreate
it on another machine with minimal manual effort.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
			handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
		logger = slog.New(handler)
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(snapshotCmd)
	// rootCmd.AddCommand(restoreCmd)
	// rootCmd.AddCommand(validateCmd)
	// rootCmd.AddCommand(diffCmd)
}
