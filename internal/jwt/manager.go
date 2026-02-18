package jwt

import (
	"fmt"
	"log/slog"
	"prod3-2026/internal/models"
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

func (m *Manager) GenerateDecisionID(decisionId uuid.UUID, value string, datatype *models.FlagDataType, variantId uuid.UUID, variantName string, expID *uuid.UUID, subjectKey string) (string, error) {
	claims := jwt.MapClaims{
		"decision_id": decisionId.String(),
		"value":       value,
		"datatype":    datatype,
		"sub":         subjectKey,
	}
	if variantId != uuid.Nil {
		claims["variant_id"] = variantId.String()
	}
	if variantName != "" {
		claims["variant_name"] = variantName
	}
	if expID != nil {
		claims["exp_id"] = expID.String()
	}

	id := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	idString, err := id.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("failed to sign decision ID: %w", err)
	}

	return idString, nil
}

func (m *Manager) ParseDecisionID(idString string) (uuid.UUID, string, *models.FlagDataType, *uuid.UUID, string, *uuid.UUID, string, error) {
	token, err := jwt.Parse(idString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil || !token.Valid {
		return uuid.Nil, "", nil, nil, "", nil, "", fmt.Errorf("invalid decision ID")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, "", nil, nil, "", nil, "", fmt.Errorf("invalid decision ID claims")
	}

	var variantId *uuid.UUID
	var variantName string
	var expID *uuid.UUID
	var decID uuid.UUID

	decIDStr, _ := claims["decision_id"].(string)
	if decIDStr != "" {
		did, err := uuid.Parse(decIDStr)
		if err == nil {
			decID = did
		} else {
			slog.Default().Error("failed to parse decision_id")
		}
	}
	sub, _ := claims["sub"].(string)
	value, _ := claims["value"].(string)
	dt, _ := claims["datatype"].(string)
	variantIdStr, ok := claims["variant_id"].(string)
	if ok {
		vid, err := uuid.Parse(variantIdStr)
		if err == nil {
			variantId = &vid
		} else {
			slog.Default().Error("failed to parse variant_id")
		}
	}

	varName, ok := claims["variant_name"].(string)
	if ok {
		variantName = varName
	}

	expIDStr, ok := claims["exp_id"].(string)
	if ok {
		eid, err := uuid.Parse(expIDStr)
		if err == nil {
			expID = &eid
		} else {
			slog.Default().Error("failed to parse exp_id")
		}
	}

	return decID, value, (*models.FlagDataType)(&dt), variantId, variantName, expID, sub, nil
}
