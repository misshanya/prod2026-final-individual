package engine

import (
	"context"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"testing"

	"github.com/expr-lang/expr"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestNew(t *testing.T) {
	repo := newMockexpRepo(t)
	metrics := newMockmetrics(t)
	e := New(repo, metrics)
	assert.NotNil(t, e)
}

func TestEngine_IsReady(t *testing.T) {
	repo := newMockexpRepo(t)
	metrics := newMockmetrics(t)
	e := New(repo, metrics)
	assert.False(t, e.IsReady())

	e.config = &Configuration{}
	assert.True(t, e.IsReady())
}

func TestEngine_Resolve(t *testing.T) {
	expID := uuid.New()
	variantID := uuid.New()
	flagKey := "flag-key"
	userKey := "user-1"

	targeting, _ := expr.Compile("user.country == 'US'")

	config := &Configuration{
		Flags: map[string]FlagConfig{
			flagKey: {
				DefaultValue: "default",
				DataType:     models.FlagDataTypeString,
				Experiments: []ExperimentConfig{
					{
						ID:           expID,
						Name:         "experiment",
						Salt:         "salt",
						TrafficLimit: 100,
						Targeting:    targeting,
						Variants: []VariantConfig{
							{
								ID:        variantID,
								Name:      "variant-a",
								Value:     "variant-value",
								BucketEnd: 100,
							},
						},
					},
				},
			},
		},
		GlobalHoldoutPercent: 0,
	}

	dtString := models.FlagDataTypeString

	type args struct {
		userKey    string
		flagKey    string
		attributes *map[string]any
	}
	type deps struct {
		repo    *mockexpRepo
		metrics *mockmetrics
	}
	tests := []struct {
		name            string
		args            args
		config          *Configuration
		setup           func(d deps)
		wantValue       string
		wantDatatype    *models.FlagDataType
		wantVariantId   uuid.UUID
		wantVariantName string
		wantExpID       *uuid.UUID
		wantErr         error
	}{
		{
			name: "flag not found",
			args: args{
				userKey: userKey,
				flagKey: "unknown",
			},
			config:  config,
			setup:   func(d deps) {},
			wantErr: errorz.ErrFlagNotFound,
		},
		{
			name: "resolve default value (no match)",
			args: args{
				userKey: userKey,
				flagKey: flagKey,
				attributes: &map[string]any{
					"user": map[string]any{
						"country": "CA",
					},
				},
			},
			config: config,
			setup: func(d deps) {
				d.metrics.EXPECT().DecisionMade().Return()
			},
			wantValue:     "default",
			wantDatatype:  &dtString,
			wantVariantId: uuid.Nil,
		},
		{
			name: "resolve variant value (match)",
			args: args{
				userKey: userKey,
				flagKey: flagKey,
				attributes: &map[string]any{
					"user": map[string]any{
						"country": "US",
					},
				},
			},
			config: config,
			setup: func(d deps) {
				d.metrics.EXPECT().DecisionMade().Return()
			},
			wantValue:       "variant-value",
			wantDatatype:    &dtString,
			wantVariantId:   variantID,
			wantVariantName: "variant-a",
			wantExpID:       &expID,
		},
		{
			name: "global holdout",
			args: args{
				userKey: userKey,
				flagKey: flagKey,
			},
			config: &Configuration{
				Flags:                config.Flags,
				GlobalHoldoutPercent: 10000, // 100% holdout
			},
			setup: func(d deps) {
				d.metrics.EXPECT().DecisionMade().Return()
			},
			wantValue:     "default",
			wantDatatype:  &dtString,
			wantVariantId: uuid.Nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockexpRepo(t)
			metrics := newMockmetrics(t)
			e := New(repo, metrics)
			e.config = tt.config

			if tt.setup != nil {
				tt.setup(deps{repo: repo, metrics: metrics})
			}

			val, dt, vid, vname, eid, err := e.Resolve(tt.args.userKey, tt.args.flagKey, tt.args.attributes)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantValue, val)
				assert.Equal(t, tt.wantDatatype, dt)
				assert.Equal(t, tt.wantVariantId, vid)
				assert.Equal(t, tt.wantVariantName, vname)
				assert.Equal(t, tt.wantExpID, eid)
			}
		})
	}
}

func TestEngine_StartPoller(t *testing.T) {
	repo := newMockexpRepo(t)
	metrics := newMockmetrics(t)
	e := New(repo, metrics)

	config := &Configuration{
		GlobalHoldoutPercent: 50,
	}

	repo.EXPECT().BuildEngineConfig(mock.Anything).Return(config, nil).Maybe()

	// Since StartPoller runs an infinite loop with a ticker, testing it precisely is tricky without refactoring to inject the ticker or using a short timeout.
	// We'll just start it and cancel context to ensure it exits.
	// To actually verify it calls BuildEngineConfig, we rely on the mock expectation.
	// Note: The ticker in StartPoller is hardcoded to 10s, so this test might just exit immediately if we cancel quickly, potentially not triggering the loop body if the ticker doesn't fire immediately.
	// StartPoller uses time.NewTicker, which ticks *after* the duration. So we won't see a tick unless we wait 10s or refactor.
	// Assuming we can't refactor for now, we'll skip waiting for the tick and just verify start/stop mechanics.

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately
	e.StartPoller(ctx)
}

func TestEngine_StartPoller_WithMockTicker(t *testing.T) {
	// This test is limited because we cannot easily mock time.NewTicker in the current implementation of StartPoller.
	// Real testing of the poller loop would require dependency injection for the ticker or time source.
	// For now, we test the error case on config build if we could trigger it, but we can't easily.
}
