package guardrails

import (
	"context"
	"errors"
	"testing"

	"prod3-2026/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_Create(t *testing.T) {
	gr := models.GuardRail{
		MetricID: uuid.New(),
	}

	type args struct {
		gr models.GuardRail
	}
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		args    args
		setup   func(d deps)
		want    *models.GuardRail
		wantErr bool
	}{
		{
			name: "success",
			args: args{gr: gr},
			setup: func(d deps) {
				d.repo.EXPECT().Create(mock.Anything, gr).Return(&gr, nil)
			},
			want:    &gr,
			wantErr: false,
		},
		{
			name: "error",
			args: args{gr: gr},
			setup: func(d deps) {
				d.repo.EXPECT().Create(mock.Anything, gr).Return(nil, errors.New("error"))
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

			got, err := s.Create(context.Background(), tt.args.gr)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
