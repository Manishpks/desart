package cmd

import (
	"fmt"

	"github.com/desart/desart/internal/snapshot"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff <old-snapshot> <new-snapshot>",
	Short: "Compare two snapshots",
	Long:  "Compares two snapshots and shows the differences.",
	Args:  cobra.ExactArgs(2),
	RunE:  runDiff,
}

func runDiff(cmd *cobra.Command, args []string) error {
	oldFile := args[0]
	newFile := args[1]

	logger.Info("Comparing snapshots", "old", oldFile, "new", newFile)

	// Load snapshots
	oldSnap, err := snapshot.LoadFromFile(oldFile)
	if err != nil {
		logger.Error("Failed to load old snapshot", "error", err)
		return err
	}

	newSnap, err := snapshot.LoadFromFile(newFile)
	if err != nil {
		logger.Error("Failed to load new snapshot", "error", err)
		return err
	}

	fmt.Printf("Comparing %s → %s\n\n", oldFile, newFile)

	// Compare languages
	if len(oldSnap.Languages) > 0 || len(newSnap.Languages) > 0 {
		fmt.Println("Languages:")
		allLangs := make(map[string]bool)
		for lang := range oldSnap.Languages {
			allLangs[lang] = true
		}
		for lang := range newSnap.Languages {
			allLangs[lang] = true
		}

		for lang := range allLangs {
			oldLang, oldExists := oldSnap.Languages[lang]
			newLang, newExists := newSnap.Languages[lang]

			if !oldExists {
				fmt.Printf("  + %s %s\n", lang, newLang.Version)
			} else if !newExists {
				fmt.Printf("  - %s %s\n", lang, oldLang.Version)
			} else if oldLang.Version != newLang.Version {
				fmt.Printf("  ~ %s %s → %s\n", lang, oldLang.Version, newLang.Version)
			}
		}
		fmt.Println()
	}

	// Compare tools
	if len(oldSnap.Tools) > 0 || len(newSnap.Tools) > 0 {
		fmt.Println("Tools:")

		// Create maps for easier comparison
		oldTools := make(map[string]string)
		newTools := make(map[string]string)

		for _, tool := range oldSnap.Tools {
			oldTools[tool.Name] = tool.Version
		}
		for _, tool := range newSnap.Tools {
			newTools[tool.Name] = tool.Version
		}

		allTools := make(map[string]bool)
		for tool := range oldTools {
			allTools[tool] = true
		}
		for tool := range newTools {
			allTools[tool] = true
		}

		for tool := range allTools {
			oldVer, oldExists := oldTools[tool]
			newVer, newExists := newTools[tool]

			if !oldExists {
				fmt.Printf("  + %s\n", tool)
			} else if !newExists {
				fmt.Printf("  - %s\n", tool)
			} else if oldVer != newVer {
				fmt.Printf("  ~ %s %s → %s\n", tool, oldVer, newVer)
			}
		}
		fmt.Println()
	}

	fmt.Println("✓ Diff complete")
	return nil
}
