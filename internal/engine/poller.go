package engine

import (
	"context"
	"time"
)

type expRepo interface {
	BuildEngineConfig(ctx context.Context) (*Configuration, error)
}

func (e *Engine) StartPoller(ctx context.Context) {
	ticker := time.NewTicker(time.Second * 10)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			newConfig, err := e.expRepo.BuildEngineConfig(ctx)
			if err != nil {
				continue
			}

			e.mu.Lock()
			e.config = newConfig
			e.mu.Unlock()
		}
	}
}
