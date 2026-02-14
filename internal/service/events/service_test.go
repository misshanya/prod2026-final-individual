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

func TestService_CreateNewType(t *testing.T) {
	id := uuid.New()
	eventType := models.EventType{
		ID:   id,
		Name: "click",
	}

	type args struct {
		eventType models.EventType
	}
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		args    args
		setup   func(d deps)
		want    *models.EventType
		wantErr bool
	}{
		{
			name: "success",
			args: args{eventType: eventType},
			setup: func(d deps) {
				d.repo.EXPECT().CreateNewType(mock.Anything, eventType).Return(&eventType, nil)
			},
			want:    &eventType,
			wantErr: false,
		},
		{
			name: "repo error",
			args: args{eventType: eventType},
			setup: func(d deps) {
				d.repo.EXPECT().CreateNewType(mock.Anything, eventType).Return(nil, errors.New("repo error"))
			},
			want:    nil,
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

			got, err := s.CreateNewType(context.Background(), tt.args.eventType)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_ListEventTypes(t *testing.T) {
	type args struct {
		limit  int32
		offset int32
	}
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		args    args
		setup   func(d deps)
		want    []*models.EventType
		wantErr bool
	}{
		{
			name: "success",
			args: args{limit: 10, offset: 0},
			setup: func(d deps) {
				d.repo.EXPECT().ListEventTypes(mock.Anything, int32(10), int32(0)).
					Return([]*models.EventType{}, nil)
			},
			want:    []*models.EventType{},
			wantErr: false,
		},
		{
			name: "repo error",
			args: args{limit: 10, offset: 0},
			setup: func(d deps) {
				d.repo.EXPECT().ListEventTypes(mock.Anything, int32(10), int32(0)).
					Return(nil, errors.New("repo error"))
			},
			want:    nil,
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

			got, err := s.ListEventTypes(context.Background(), tt.args.limit, tt.args.offset)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_DeleteEventType(t *testing.T) {
	name := "click"
	type args struct {
		name string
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
			args: args{name: name},
			setup: func(d deps) {
				d.repo.EXPECT().DeleteEventType(mock.Anything, name).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "repo error",
			args: args{name: name},
			setup: func(d deps) {
				d.repo.EXPECT().DeleteEventType(mock.Anything, name).Return(errors.New("repo error"))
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

			err := s.DeleteEventType(context.Background(), tt.args.name)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
