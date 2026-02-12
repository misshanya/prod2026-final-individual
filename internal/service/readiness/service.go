package readiness

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type service struct {
	db *pgxpool.Pool // это не протечка di, это техническое решение для рединесс)
}

func New(db *pgxpool.Pool) *service {
	return &service{db: db}
}

func (s *service) IsReady(ctx context.Context) bool {
	err := s.db.Ping(ctx)
	return err == nil
}
