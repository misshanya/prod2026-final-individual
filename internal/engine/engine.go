package engine

import (
	"prod3-2026/internal/errorz"
	"sync"

	"github.com/expr-lang/expr"
	"github.com/google/uuid"
	"github.com/spaolacci/murmur3"
)

type Engine struct {
	mu      sync.RWMutex
	config  *Configuration
	expRepo expRepo
}

func New(repo expRepo) *Engine {
	return &Engine{
		config: &Configuration{
			Flags: make(map[string]FlagConfig),
		},
		expRepo: repo,
	}
}

func (e *Engine) Resolve(userKey string, flagKey string, attributes *map[string]any) (value string, variantId uuid.UUID, variantName string, expID *uuid.UUID, err error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	cfg := e.config

	flag, ok := cfg.Flags[flagKey]
	if !ok {
		return "", uuid.Nil, "", nil, errorz.ErrFlagNotFound
	}

	value = flag.DefaultValue

	for _, exp := range flag.Experiments {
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
				return variant.Value, variant.ID, variant.Name, &exp.ID, nil
			}
		}
	}

	return value, uuid.Nil, "", nil, nil
}
