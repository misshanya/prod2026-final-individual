package engine

import (
	"prod3-2026/internal/models"

	"github.com/expr-lang/expr/vm"
	"github.com/google/uuid"
)

type Configuration struct {
	Flags                map[string]FlagConfig
	GlobalHoldoutPercent uint32
	ConflictGroups       map[string][]uuid.UUID
}

type FlagConfig struct {
	DefaultValue string
	DataType     models.FlagDataType
	Experiments  []ExperimentConfig
}

type ExperimentConfig struct {
	ID           uuid.UUID
	Name         string
	Salt         string
	TrafficLimit uint32
	Targeting    *vm.Program
	Variants     []VariantConfig
}

type VariantConfig struct {
	ID        uuid.UUID
	Name      string
	Value     string
	BucketEnd uint32
}
