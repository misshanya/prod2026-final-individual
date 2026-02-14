package readiness

import (
	"context"
	"prod3-2026/internal/engine"

	"github.com/jackc/pgx/v5/pgxpool"
)

type service struct {
	db     *pgxpool.Pool // это не протечка di, это техническое решение для рединесс)
	engine *engine.Engine
}

func New(db *pgxpool.Pool, engine *engine.Engine) *service {
	return &service{db: db, engine: engine}
}

func (s *service) IsReady(ctx context.Context) bool {
	err := s.db.Ping(ctx)
	engineReady := s.engine.IsReady()
	return err == nil && engineReady
}
