package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const tokenIssuer = "askep"

var ErrInvalidToken = errors.New("token tidak valid")

type TokenManager struct {
	secret []byte
	ttl    time.Duration
}

type TokenClaims struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	ExpiresAt time.Time
}

type claims struct {
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

func NewTokenManager(secret string, ttl time.Duration) *TokenManager {
	return &TokenManager{secret: []byte(secret), ttl: ttl}
}

func (m *TokenManager) Issue(userID, sessionID uuid.UUID, now time.Time) (string, time.Time, error) {
	issuedAt := now.UTC()
	expiresAt := issuedAt.Add(m.ttl)
	claims := claims{
		SessionID: sessionID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(issuedAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("menandatangani token: %w", err)
	}
	return signed, expiresAt, nil
}

func (m *TokenManager) Parse(tokenString string, now time.Time) (TokenClaims, error) {
	parsedClaims := &claims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		parsedClaims,
		func(token *jwt.Token) (any, error) {
			if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, ErrInvalidToken
			}
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(func() time.Time { return now.UTC() }),
	)
	if err != nil || !token.Valid {
		return TokenClaims{}, ErrInvalidToken
	}
	if parsedClaims.Subject == "" || parsedClaims.SessionID == "" || parsedClaims.ExpiresAt == nil {
		return TokenClaims{}, ErrInvalidToken
	}

	userID, err := uuid.Parse(parsedClaims.Subject)
	if err != nil {
		return TokenClaims{}, ErrInvalidToken
	}
	sessionID, err := uuid.Parse(parsedClaims.SessionID)
	if err != nil {
		return TokenClaims{}, ErrInvalidToken
	}

	return TokenClaims{
		UserID:    userID,
		SessionID: sessionID,
		ExpiresAt: parsedClaims.ExpiresAt.Time,
	}, nil
}
