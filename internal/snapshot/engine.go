package snapshot

import (
	"context"
	"log/slog"
	"os"
	"runtime"

	"github.com/desart/desart/internal/registry"
	"github.com/desart/desart/pkg/models"
)

type Engine struct {
	registry *registry.Registry
	logger   *slog.Logger
}

func NewEngine(reg *registry.Registry, logger *slog.Logger) *Engine {
	return &Engine{
		registry: reg,
		logger:   logger,
	}
}

func (e *Engine) Create(ctx context.Context) (*models.Snapshot, error) {
	e.logger.Info("Starting snapshot creation")

	snapshot := models.NewSnapshot()

	snapshot.System = models.SystemInfo{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}

	shell := getShell()
	snapshot.System.Shell = shell

	providers := e.registry.All()
	for name, provider := range providers {
		e.logger.Info("Snapshotting provider", "provider", name)

		data, err := provider.Snapshot(ctx)
		if err != nil {
			e.logger.Warn("Provider snapshot failed", "provider", name, "error", err)
			continue
		}

		if data != nil {
			snapshot.Custom[name] = data

			switch v := data.(type) {
			case map[string]models.Language:
				for langName, langData := range v {
					snapshot.Languages[langName] = langData
				}
			case []models.Tool:
				snapshot.Tools = append(snapshot.Tools, v...)
			case *models.EditorInfo:
				snapshot.Editor = *v
			}
		}
	}

	e.logger.Info("Snapshot creation completed")
	return snapshot, nil
}

func getShell() string {
	shell := os.Getenv("SHELL")
	if shell != "" {
		return shell
	}
	return "unknown"
}
