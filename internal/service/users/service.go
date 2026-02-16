package users

import (
	"context"
	"fmt"
	"prod3-2026/internal/errorz"
	"prod3-2026/internal/models"
	"prod3-2026/pkg/crypto"

	"github.com/google/uuid"
)

type repo interface {
	CreateUser(ctx context.Context, email, password string, role models.UserRole) (*models.User, error)
	GetUser(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	ListUsers(ctx context.Context, limit, offset int32) ([]*models.User, error)
	UpdateUser(ctx context.Context, id uuid.UUID, email, password *string, role *models.UserRole) (*models.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
	GetExperimenter(ctx context.Context, id uuid.UUID) (*models.UserWithSettings, error)
}

type jwtManager interface {
	GenerateToken(userID uuid.UUID, role string) (string, int64, error)
}

type service struct {
	repo       repo
	jwtManager jwtManager
}

func New(repo repo, manager jwtManager) *service {
	return &service{
		repo:       repo,
		jwtManager: manager,
	}
}

func (s *service) CreateUser(ctx context.Context, email, password string, role models.UserRole) (*models.User, error) {
	hash, err := crypto.GenerateHash(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	return s.repo.CreateUser(ctx, email, hash, role)
}

func (s *service) Login(ctx context.Context, email string, password string) (*models.User, string, error) {
	u, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, "", err
	}

	ok, err := crypto.ComparePasswordAndHash(password, u.Password)
	if err != nil {
		return nil, "", err
	}
	if !ok {
		return nil, "", errorz.ErrInvalidCredentials
	}

	token, _, err := s.jwtManager.GenerateToken(u.ID, string(u.Role))
	if err != nil {
		return nil, "", err
	}

	return u, token, nil
}

func (s *service) GetUser(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return s.repo.GetUser(ctx, id)
}

func (s *service) GetExperimenter(ctx context.Context, id uuid.UUID) (*models.UserWithSettings, error) {
	exp, err := s.repo.GetExperimenter(ctx, id)
	if err != nil {
		return nil, err
	}
	if exp.Role != models.UserRoleExperimenter {
		return nil, errorz.ErrUserIsNotExperimenter
	}
	return exp, nil
}

func (s *service) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	return s.repo.GetUserByEmail(ctx, email)
}

func (s *service) ListUsers(ctx context.Context, pageSize, offset int32) ([]*models.User, error) {
	return s.repo.ListUsers(ctx, pageSize, offset)
}

func (s *service) UpdateUser(ctx context.Context, id uuid.UUID, email, password *string, role *models.UserRole, requesterRole models.UserRole) (*models.User, error) {
	if requesterRole != models.UserRoleAdmin && role != nil {
		return nil, errorz.ErrForbidden
	}

	var newPasswordHash *string
	if password != nil {
		h, err := crypto.GenerateHash(*password)
		if err != nil {
			return nil, err
		}
		newPasswordHash = &h
	}

	return s.repo.UpdateUser(ctx, id, email, newPasswordHash, role)
}

func (s *service) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteUser(ctx, id)
}
