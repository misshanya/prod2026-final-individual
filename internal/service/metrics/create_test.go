package metrics

import (
	"context"
	"errors"
	"testing"

	"prod3-2026/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_Create(t *testing.T) {
	metric := models.Metric{
		Key:       "key",
		Name:      "name",
		EventName: "event",
		Type:      "binomial",
	}

	type args struct {
		m models.Metric
	}
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		args    args
		setup   func(d deps)
		want    *models.Metric
		wantErr bool
	}{
		{
			name: "success",
			args: args{m: metric},
			setup: func(d deps) {
				d.repo.EXPECT().Create(mock.Anything, metric).Return(&metric, nil)
			},
			want:    &metric,
			wantErr: false,
		},
		{
			name: "error",
			args: args{m: metric},
			setup: func(d deps) {
				d.repo.EXPECT().Create(mock.Anything, metric).Return(nil, errors.New("error"))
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

			got, err := s.Create(context.Background(), tt.args.m)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
