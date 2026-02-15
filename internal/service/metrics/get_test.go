package metrics

import (
	"context"
	"errors"
	"testing"

	"prod3-2026/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_Get(t *testing.T) {
	id := uuid.New()
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		setup   func(d deps)
		want    *models.Metric
		wantErr bool
	}{
		{
			name: "success",
			setup: func(d deps) {
				d.repo.EXPECT().Get(mock.Anything, id).Return(&models.Metric{ID: id}, nil)
			},
			want:    &models.Metric{ID: id},
			wantErr: false,
		},
		{
			name: "error",
			setup: func(d deps) {
				d.repo.EXPECT().Get(mock.Anything, id).Return(nil, errors.New("error"))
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

			got, err := s.Get(context.Background(), id)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_List(t *testing.T) {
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
		want    []*models.Metric
		wantErr bool
	}{
		{
			name: "success",
			args: args{limit: 10, offset: 0},
			setup: func(d deps) {
				d.repo.EXPECT().List(mock.Anything, int32(10), int32(0)).
					Return([]*models.Metric{}, nil)
			},
			want:    []*models.Metric{},
			wantErr: false,
		},
		{
			name: "error",
			args: args{limit: 10, offset: 0},
			setup: func(d deps) {
				d.repo.EXPECT().List(mock.Anything, int32(10), int32(0)).
					Return(nil, errors.New("error"))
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

			got, err := s.List(context.Background(), tt.args.limit, tt.args.offset)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
