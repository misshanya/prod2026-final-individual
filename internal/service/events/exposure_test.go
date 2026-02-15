package events

import (
	"context"
	"errors"
	"testing"
	"time"

	"prod3-2026/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_SendExposureEvent(t *testing.T) {
	decisionID := uuid.New()
	timestamp := time.Now()
	event := models.ExposureEvent{
		DecisionID: decisionID,
		SubjectKey: "user-1",
		Timestamp:  timestamp,
	}

	type args struct {
		event models.ExposureEvent
	}
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		args    args
		setup   func(d deps)
		wantErr bool
	}{
		{
			name: "success",
			args: args{event: event},
			setup: func(d deps) {
				d.repo.EXPECT().SendExposureEvent(mock.Anything, event).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "repo error",
			args: args{event: event},
			setup: func(d deps) {
				d.repo.EXPECT().SendExposureEvent(mock.Anything, event).Return(errors.New("repo error"))
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			s := New(repo)

			if tt.setup != nil {
				tt.setup(deps{repo: repo})
			}

			err := s.SendExposureEvent(context.Background(), tt.args.event)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
