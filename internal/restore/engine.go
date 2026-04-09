package restore

import (
	"context"
	"log/slog"

	"github.com/desart/desart/internal/registry"
	"github.com/desart/desart/pkg/models"
)

// Action represents a planned restoration action
type Action struct {
	Provider string
	Message  string
}

// Engine coordinates snapshot restoration
type Engine struct {
	registry *registry.Registry
	logger   *slog.Logger
}

// NewEngine creates a new restore engine
func NewEngine(reg *registry.Registry, logger *slog.Logger) *Engine {
	return &Engine{
		registry: reg,
		logger:   logger,
	}
}

// Plan generates a dry-run plan without applying changes
func (e *Engine) Plan(ctx context.Context, snapshot *models.Snapshot) ([]Action, error) {
	e.logger.Info("Planning restore operation")

	var actions []Action

	// Validate all providers
	providers := e.registry.All()
	for name, provider := range providers {
		e.logger.Info("Validating provider", "provider", name)

		// Get provider-specific data from snapshot
		config, exists := snapshot.Custom[name]
		if !exists {
			continue
		}

		// Validate configuration
		err := provider.Validate(ctx, config)
		if err != nil {
			e.logger.Warn("Provider validation failed", "provider", name, "error", err)
			actions = append(actions, Action{
				Provider: name,
				Message:  "⚠ Validation failed: " + err.Error(),
			})
			continue
		}

		actions = append(actions, Action{
			Provider: name,
			Message:  "✓ Ready to restore " + name,
		})
	}

	e.logger.Info("Restore plan created", "actions", len(actions))
	return actions, nil
}

// Apply executes the restore operation
func (e *Engine) Apply(ctx context.Context, snapshot *models.Snapshot) error {
	e.logger.Info("Starting restore operation")

	providers := e.registry.All()
	for name, provider := range providers {
		e.logger.Info("Restoring provider", "provider", name)

		// Get provider-specific data from snapshot
		config, exists := snapshot.Custom[name]
		if !exists {
			continue
		}

		// Execute restore
		err := provider.Restore(ctx, config)
		if err != nil {
			e.logger.Error("Provider restore failed", "provider", name, "error", err)
			return err
		}
	}

	e.logger.Info("Restore operation completed")
	return nil
}
