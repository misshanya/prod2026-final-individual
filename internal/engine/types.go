package engine

import "github.com/google/uuid"

type Configuration struct {
	Flags map[string]FlagConfig
}

type FlagConfig struct {
	DefaultValue string
	Experiments  []ExperimentConfig
}

type ExperimentConfig struct {
	ID           uuid.UUID
	Name         string
	Salt         string
	TrafficLimit uint32
	Variants     []VariantConfig
}

type VariantConfig struct {
	ID        uuid.UUID
	Name      string
	Value     string
	BucketEnd uint32
}
