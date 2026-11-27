package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"sitemonitor/internal/model"
)

type TokenService struct {
	secretKey string
}

func NewTokenService(secretKey string) *TokenService {
	return &TokenService{
		secretKey: secretKey,
	}
}

func (s *TokenService) GenerateToken(userID int64) (string, error) {
	now := time.Now()
	expiresAt := now.Add(24 * time.Hour)

	claims := &model.TokenClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(s.secretKey))

	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func (s *TokenService) ValidateToken(tokenString string) (int64, error) {
	claims := &model.TokenClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims,
		func(token *jwt.Token) (interface{}, error) {

			return []byte(s.secretKey), nil
		},

		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return 0, err
	}

	if !token.Valid {
		return 0, errors.New("недействительный токен")
	}
	return claims.UserID, nil
}
