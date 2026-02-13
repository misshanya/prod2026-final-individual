package users

import (
	"context"
	"errors"
	"testing"

	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/pkg/crypto"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_CreateUser(t *testing.T) {
	type args struct {
		email    string
		password string
		role     models.UserRole
	}
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		args    args
		setup   func(d deps)
		want    *models.User
		wantErr bool
	}{
		{
			name: "success",
			args: args{
				email:    "test@example.com",
				password: "password123",
				role:     models.UserRoleViewer,
			},
			setup: func(d deps) {
				d.repo.EXPECT().CreateUser(mock.Anything, "test@example.com", mock.AnythingOfType("string"), models.UserRoleViewer).
					Return(&models.User{Email: "test@example.com"}, nil)
			},
			want:    &models.User{Email: "test@example.com"},
			wantErr: false,
		},
		{
			name: "repo error",
			args: args{
				email:    "test@example.com",
				password: "password123",
				role:     models.UserRoleViewer,
			},
			setup: func(d deps) {
				d.repo.EXPECT().CreateUser(mock.Anything, "test@example.com", mock.AnythingOfType("string"), models.UserRoleViewer).
					Return(nil, errors.New("repo error"))
			},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			jwtMgr := newMockjwtManager(t)
			s := New(repo, jwtMgr)

			if tt.setup != nil {
				tt.setup(deps{repo: repo})
			}

			got, err := s.CreateUser(context.Background(), tt.args.email, tt.args.password, tt.args.role)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_Login(t *testing.T) {
	hashedPassword, _ := crypto.GenerateHash("password123")
	userID := uuid.New()

	type args struct {
		email    string
		password string
	}
	type deps struct {
		repo   *mockrepo
		jwtMgr *mockjwtManager
	}
	tests := []struct {
		name      string
		args      args
		setup     func(d deps)
		wantUser  *models.User
		wantToken string
		wantErr   bool
	}{
		{
			name: "success",
			args: args{
				email:    "test@example.com",
				password: "password123",
			},
			setup: func(d deps) {
				user := &models.User{
					ID:       userID,
					Email:    "test@example.com",
					Password: hashedPassword,
					Role:     models.UserRoleViewer,
				}
				d.repo.EXPECT().GetUserByEmail(mock.Anything, "test@example.com").Return(user, nil)
				d.jwtMgr.EXPECT().GenerateToken(userID, string(models.UserRoleViewer)).Return("token", 3600, nil)
			},
			wantUser: &models.User{
				ID:       userID,
				Email:    "test@example.com",
				Password: hashedPassword,
				Role:     models.UserRoleViewer,
			},
			wantToken: "token",
			wantErr:   false,
		},
		{
			name: "user not found",
			args: args{
				email:    "test@example.com",
				password: "password123",
			},
			setup: func(d deps) {
				d.repo.EXPECT().GetUserByEmail(mock.Anything, "test@example.com").Return(nil, errors.New("not found"))
			},
			wantUser:  nil,
			wantToken: "",
			wantErr:   true,
		},
		{
			name: "invalid password",
			args: args{
				email:    "test@example.com",
				password: "wrongpassword",
			},
			setup: func(d deps) {
				user := &models.User{
					ID:       userID,
					Email:    "test@example.com",
					Password: hashedPassword,
					Role:     models.UserRoleViewer,
				}
				d.repo.EXPECT().GetUserByEmail(mock.Anything, "test@example.com").Return(user, nil)
			},
			wantUser:  nil,
			wantToken: "",
			wantErr:   true,
		},
		{
			name: "jwt error",
			args: args{
				email:    "test@example.com",
				password: "password123",
			},
			setup: func(d deps) {
				user := &models.User{
					ID:       userID,
					Email:    "test@example.com",
					Password: hashedPassword,
					Role:     models.UserRoleViewer,
				}
				d.repo.EXPECT().GetUserByEmail(mock.Anything, "test@example.com").Return(user, nil)
				d.jwtMgr.EXPECT().GenerateToken(userID, string(models.UserRoleViewer)).Return("", 0, errors.New("jwt error"))
			},
			wantUser:  nil,
			wantToken: "",
			wantErr:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			jwtMgr := newMockjwtManager(t)
			s := New(repo, jwtMgr)

			if tt.setup != nil {
				tt.setup(deps{repo: repo, jwtMgr: jwtMgr})
			}

			user, token, err := s.Login(context.Background(), tt.args.email, tt.args.password)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantUser, user)
				assert.Equal(t, tt.wantToken, token)
			}
		})
	}
}

func TestService_GetUser(t *testing.T) {
	id := uuid.New()
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		id      uuid.UUID
		setup   func(d deps)
		want    *models.User
		wantErr bool
	}{
		{
			name: "success",
			id:   id,
			setup: func(d deps) {
				d.repo.EXPECT().GetUser(mock.Anything, id).Return(&models.User{ID: id}, nil)
			},
			want:    &models.User{ID: id},
			wantErr: false,
		},
		{
			name: "error",
			id:   id,
			setup: func(d deps) {
				d.repo.EXPECT().GetUser(mock.Anything, id).Return(nil, errors.New("error"))
			},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			s := New(repo, nil)
			if tt.setup != nil {
				tt.setup(deps{repo: repo})
			}
			got, err := s.GetUser(context.Background(), tt.id)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_GetUserByEmail(t *testing.T) {
	email := "test@example.com"
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		email   string
		setup   func(d deps)
		want    *models.User
		wantErr bool
	}{
		{
			name:  "success",
			email: email,
			setup: func(d deps) {
				d.repo.EXPECT().GetUserByEmail(mock.Anything, email).Return(&models.User{Email: email}, nil)
			},
			want:    &models.User{Email: email},
			wantErr: false,
		},
		{
			name:  "error",
			email: email,
			setup: func(d deps) {
				d.repo.EXPECT().GetUserByEmail(mock.Anything, email).Return(nil, errors.New("error"))
			},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			s := New(repo, nil)
			if tt.setup != nil {
				tt.setup(deps{repo: repo})
			}
			got, err := s.GetUserByEmail(context.Background(), tt.email)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_ListUsers(t *testing.T) {
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		limit   int32
		offset  int32
		setup   func(d deps)
		want    []*models.User
		wantErr bool
	}{
		{
			name:   "success",
			limit:  10,
			offset: 0,
			setup: func(d deps) {
				d.repo.EXPECT().ListUsers(mock.Anything, int32(10), int32(0)).Return([]*models.User{}, nil)
			},
			want:    []*models.User{},
			wantErr: false,
		},
		{
			name:   "error",
			limit:  10,
			offset: 0,
			setup: func(d deps) {
				d.repo.EXPECT().ListUsers(mock.Anything, int32(10), int32(0)).Return(nil, errors.New("error"))
			},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			s := New(repo, nil)
			if tt.setup != nil {
				tt.setup(deps{repo: repo})
			}
			got, err := s.ListUsers(context.Background(), tt.limit, tt.offset)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_UpdateUser(t *testing.T) {
	id := uuid.New()
	email := "new@example.com"
	password := "newpass"
	role := models.UserRoleAdmin

	type args struct {
		id            uuid.UUID
		email         *string
		password      *string
		role          *models.UserRole
		requesterRole models.UserRole
	}
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		args    args
		setup   func(d deps)
		want    *models.User
		wantErr bool
		errIs   error
	}{
		{
			name: "success update all",
			args: args{
				id:            id,
				email:         &email,
				password:      &password,
				role:          &role,
				requesterRole: models.UserRoleAdmin,
			},
			setup: func(d deps) {
				d.repo.EXPECT().UpdateUser(mock.Anything, id, &email, mock.AnythingOfType("*string"), &role).
					Return(&models.User{ID: id}, nil)
			},
			want:    &models.User{ID: id},
			wantErr: false,
		},
		{
			name: "forbidden role update",
			args: args{
				id:            id,
				email:         &email,
				password:      nil,
				role:          &role,
				requesterRole: models.UserRoleViewer,
			},
			setup:   func(d deps) {},
			want:    nil,
			wantErr: true,
			errIs:   errorz.ErrForbidden,
		},
		{
			name: "repo error",
			args: args{
				id:            id,
				email:         &email,
				password:      nil,
				role:          nil,
				requesterRole: models.UserRoleViewer,
			},
			setup: func(d deps) {
				d.repo.EXPECT().UpdateUser(mock.Anything, id, &email, (*string)(nil), (*models.UserRole)(nil)).
					Return(nil, errors.New("error"))
			},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			s := New(repo, nil)
			if tt.setup != nil {
				tt.setup(deps{repo: repo})
			}
			got, err := s.UpdateUser(context.Background(), tt.args.id, tt.args.email, tt.args.password, tt.args.role, tt.args.requesterRole)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errIs != nil {
					assert.ErrorIs(t, err, tt.errIs)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestService_DeleteUser(t *testing.T) {
	id := uuid.New()
	type deps struct {
		repo *mockrepo
	}
	tests := []struct {
		name    string
		id      uuid.UUID
		setup   func(d deps)
		wantErr bool
	}{
		{
			name: "success",
			id:   id,
			setup: func(d deps) {
				d.repo.EXPECT().DeleteUser(mock.Anything, id).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error",
			id:   id,
			setup: func(d deps) {
				d.repo.EXPECT().DeleteUser(mock.Anything, id).Return(errors.New("error"))
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockrepo(t)
			s := New(repo, nil)
			if tt.setup != nil {
				tt.setup(deps{repo: repo})
			}
			err := s.DeleteUser(context.Background(), tt.id)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func stringPtr(s string) *string {
	return &s
}
