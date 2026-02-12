package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Manager struct {
	secret        []byte
	tokenDuration time.Duration
}

func NewManager(secret string, duration time.Duration) *Manager {
	return &Manager{
		secret:        []byte(secret),
		tokenDuration: duration,
	}
}

func (m *Manager) GenerateToken(userID uuid.UUID, role string) (string, int64, error) {
	now := time.Now()
	exp := now.Add(m.tokenDuration)

	claims := jwt.MapClaims{
		"sub":  userID.String(),
		"role": role,
		"iat":  now.Unix(),
		"exp":  exp.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(m.secret)
	if err != nil {
		return "", 0, fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, int64(m.tokenDuration.Seconds()), nil
}
