package engine

import (
	"sync"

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

func (e *Engine) Resolve(userKey string, flagKey string) (value string, variantId uuid.UUID, variantName string, expID *uuid.UUID) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	cfg := e.config

	flag, ok := cfg.Flags[flagKey]
	if !ok {
		return "", uuid.Nil, "", nil
	}

	value = flag.DefaultValue

	for _, exp := range flag.Experiments {
		hash := murmur3.Sum32([]byte(userKey + exp.Salt))
		bucket := hash % 100
		if bucket >= exp.TrafficLimit {
			continue
		}

		for _, variant := range exp.Variants {
			if bucket < variant.BucketEnd {
				return variant.Value, variant.ID, variant.Name, &exp.ID
			}
		}
	}

	return value, uuid.Nil, "", nil
}
