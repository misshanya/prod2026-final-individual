package engine

import (
	"context"
	"log/slog"
	"prod3-2026/internal/models"
	"time"
)

type expRepo interface {
	GetFlags(ctx context.Context) ([]models.Flag, error)
	GetActiveExperiments(ctx context.Context) ([]models.Experiment, error)
	GetGlobalHoldout(ctx context.Context) (uint32, error)
}

func (e *Engine) StartPoller(ctx context.Context) {
	ticker := time.NewTicker(time.Second * 10) // TODO: вынести в конфиг
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			newConfig, err := e.newConfiguration(ctx)
			if err != nil {
				slog.Default().Error("failed to build engine config", "error", err)
				continue
			}

			e.mu.Lock()
			e.config = newConfig
			e.mu.Unlock()
		}
	}
}
