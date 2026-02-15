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

func TestService_SendCustomEvent(t *testing.T) {
	id := uuid.New()
	decisionID := uuid.New()
	timestamp := time.Now()
	event := models.CustomEvent{
		ID:         id,
		EventName:  "click",
		DecisionID: decisionID,
		SubjectKey: "user-1",
		Timestamp:  timestamp,
	}

	type args struct {
		event models.CustomEvent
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
				d.repo.EXPECT().SendCustomEvent(mock.Anything, event).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "repo error",
			args: args{event: event},
			setup: func(d deps) {
				d.repo.EXPECT().SendCustomEvent(mock.Anything, event).Return(errors.New("repo error"))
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

			err := s.SendCustomEvent(context.Background(), tt.args.event)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
