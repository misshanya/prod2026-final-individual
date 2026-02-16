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

func TestService_GetGuardrailTriggerLogs(t *testing.T) {
	expID := uuid.New()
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
		want    []*models.GuardRailTriggerLog
		wantErr bool
	}{
		{
			name: "success",
			args: args{limit: 10, offset: 0},
			setup: func(d deps) {
				d.repo.EXPECT().GetGuardrailTriggerLogs(mock.Anything, expID, int32(10), int32(0)).
					Return([]*models.GuardRailTriggerLog{}, nil)
			},
			want:    []*models.GuardRailTriggerLog{},
			wantErr: false,
		},
		{
			name: "error",
			args: args{limit: 10, offset: 0},
			setup: func(d deps) {
				d.repo.EXPECT().GetGuardrailTriggerLogs(mock.Anything, expID, int32(10), int32(0)).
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

			got, err := s.GetGuardrailTriggerLogs(context.Background(), expID, tt.args.limit, tt.args.offset)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
