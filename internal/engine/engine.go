package engine

import (
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"sync"
	"time"

	configtools "prod3-2026/pkg/engine_config"

	"github.com/expr-lang/expr"
	"github.com/google/uuid"
	"github.com/spaolacci/murmur3"
)

type metrics interface {
	DecisionMade()
}

type Engine struct {
	mu      sync.RWMutex
	config  *Configuration
	expRepo expRepo
	metrics metrics
}

func New(repo expRepo, metrics metrics) *Engine {
	return &Engine{
		expRepo: repo,
		metrics: metrics,
	}
}

func (e *Engine) IsReady() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.config != nil
}

func (e *Engine) Resolve(userKey string, flagKey string, attributes *map[string]any) (value string, datatype *models.FlagDataType, variantId uuid.UUID, variantName string, expID *uuid.UUID, err error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	cfg := e.config

	flag, ok := cfg.Flags[flagKey]
	if !ok {
		return "", nil, uuid.Nil, "", nil, errorz.ErrFlagNotFound
	}

	value = flag.DefaultValue
	dt := flag.DataType

	defer e.metrics.DecisionMade()

	if e.isInRestPeriod(userKey) {
		return value, &dt, uuid.Nil, "", nil, nil
	}

	for _, exp := range flag.Experiments {
		groupKey := configtools.GetConflictKey(flagKey)
		if groupIDs, ok := cfg.ConflictGroups[groupKey]; ok && len(groupIDs) > 1 {
			hash := murmur3.Sum32([]byte(userKey + "_conflict_" + groupKey))
			winnerIdx := int(hash) % len(groupIDs)
			winnerID := groupIDs[winnerIdx]

			if exp.ID != winnerID {
				return value, &dt, uuid.Nil, "", nil, nil
			}
		}

		if exp.Targeting != nil {
			out, err := expr.Run(exp.Targeting, attributes)
			if err != nil {
				continue
			}

			matched, ok := out.(bool)
			if !ok || !matched {
				continue
			}
		}

		hash := murmur3.Sum32([]byte(userKey + exp.Salt))
		bucket := hash % 100
		if bucket >= exp.TrafficLimit {
			continue
		}

		for _, variant := range exp.Variants {
			if bucket < variant.BucketEnd {
				return variant.Value, &dt, variant.ID, variant.Name, &exp.ID, nil
			}
		}
	}

	return value, &dt, uuid.Nil, "", nil, nil
}

func (e *Engine) isInRestPeriod(userKey string) bool {
	now := time.Now().UTC()
	timeSalt := now.Format("2006-01")

	hash := murmur3.Sum32([]byte(userKey + "_global_rest_" + timeSalt))
	bucket := hash % 10000

	limit := e.config.GlobalHoldoutPercent

	return bucket < limit
}
