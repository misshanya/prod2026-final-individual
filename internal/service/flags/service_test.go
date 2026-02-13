package flags

import (
	"context"
	"errors"
	"testing"

	"prod3-2026/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_CreateFlag(t *testing.T) {
	type args struct {
		id           string
		defaultValue string
		datatype     models.FlagDataType
	}
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		args    args
		setup   func(d deps)
		want    *models.Flag
		wantErr bool
	}{
		{
			name: "success",
			args: args{
				id:           "flag-1",
				defaultValue: "true",
				datatype:     models.FlagDataTypeBool,
			},
			setup: func(d deps) {
				d.repo.EXPECT().CreateFlag(mock.Anything, "flag-1", "true", models.FlagDataTypeBool).
					Return(&models.Flag{ID: "flag-1"}, nil)
			},
			want:    &models.Flag{ID: "flag-1"},
			wantErr: false,
		},
		{
			name: "repo error",
			args: args{
				id:           "flag-1",
				defaultValue: "true",
				datatype:     models.FlagDataTypeBool,
			},
			setup: func(d deps) {
				d.repo.EXPECT().CreateFlag(mock.Anything, "flag-1", "true", models.FlagDataTypeBool).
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

			got, err := s.CreateFlag(context.Background(), tt.args.id, tt.args.defaultValue, tt.args.datatype)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_GetFlag(t *testing.T) {
	id := "flag-1"
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		id      string
		setup   func(d deps)
		want    *models.Flag
		wantErr bool
	}{
		{
			name: "success",
			id:   id,
			setup: func(d deps) {
				d.repo.EXPECT().GetFlag(mock.Anything, id).Return(&models.Flag{ID: id}, nil)
			},
			want:    &models.Flag{ID: id},
			wantErr: false,
		},
		{
			name: "error",
			id:   id,
			setup: func(d deps) {
				d.repo.EXPECT().GetFlag(mock.Anything, id).Return(nil, errors.New("error"))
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
			got, err := s.GetFlag(context.Background(), tt.id)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_ListFlags(t *testing.T) {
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
		want    []*models.Flag
		wantErr bool
	}{
		{
			name: "success",
			args: args{limit: 10, offset: 0},
			setup: func(d deps) {
				d.repo.EXPECT().ListFlags(mock.Anything, int32(10), int32(0)).
					Return([]*models.Flag{}, nil)
			},
			want:    []*models.Flag{},
			wantErr: false,
		},
		{
			name: "error",
			args: args{limit: 10, offset: 0},
			setup: func(d deps) {
				d.repo.EXPECT().ListFlags(mock.Anything, int32(10), int32(0)).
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
			got, err := s.ListFlags(context.Background(), tt.args.limit, tt.args.offset)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_UpdateFlag(t *testing.T) {
	id := "flag-1"
	defaultValue := "false"
	datatype := models.FlagDataTypeBool
	type args struct {
		id           string
		defaultValue *string
		datatype     *models.FlagDataType
	}
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		args    args
		setup   func(d deps)
		want    *models.Flag
		wantErr bool
	}{
		{
			name: "success",
			args: args{
				id:           id,
				defaultValue: &defaultValue,
				datatype:     &datatype,
			},
			setup: func(d deps) {
				d.repo.EXPECT().UpdateFlag(mock.Anything, id, &defaultValue, &datatype).
					Return(&models.Flag{ID: id}, nil)
			},
			want:    &models.Flag{ID: id},
			wantErr: false,
		},
		{
			name: "error",
			args: args{
				id:           id,
				defaultValue: &defaultValue,
				datatype:     &datatype,
			},
			setup: func(d deps) {
				d.repo.EXPECT().UpdateFlag(mock.Anything, id, &defaultValue, &datatype).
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
			got, err := s.UpdateFlag(context.Background(), tt.args.id, tt.args.defaultValue, tt.args.datatype)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_DeleteFlag(t *testing.T) {
	id := "flag-1"
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		id      string
		setup   func(d deps)
		wantErr bool
	}{
		{
			name: "success",
			id:   id,
			setup: func(d deps) {
				d.repo.EXPECT().DeleteFlag(mock.Anything, id).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error",
			id:   id,
			setup: func(d deps) {
				d.repo.EXPECT().DeleteFlag(mock.Anything, id).Return(errors.New("error"))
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
			err := s.DeleteFlag(context.Background(), tt.id)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
