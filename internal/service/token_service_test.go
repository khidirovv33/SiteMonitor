package service

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"sitemonitor/internal/model"
)

func TestTokenService_GenerateToken(t *testing.T) {
	service := NewTokenService("test-secret")

	userID := int64(42)

	token, err := service.GenerateToken(userID)

	if err != nil {
		t.Fatalf("не ожидали ошибку, получили: %v", err)
	}

	if token == "" {
		t.Fatal("токен не должен быть пустым")
	}
}

func TestTokenService_ValidateToken(t *testing.T) {
	service := NewTokenService("test-secret")

	expectedUserID := int64(42)

	token, err := service.GenerateToken(expectedUserID)
	if err != nil {
		t.Fatalf("ошибка генерации токена: %v", err)
	}

	userID, err := service.ValidateToken(token)

	if err != nil {
		t.Fatalf("не ожидали ошибку проверки токена: %v", err)
	}

	if userID != expectedUserID {
		t.Errorf("ожидали UserID %d, получили %d", expectedUserID, userID)
	}
}

func TestTokenService_ValidateToken_WrongSecret(t *testing.T) {
	service := NewTokenService("correct-secret")
	anotherService := NewTokenService("wrong-secret")

	token, err := service.GenerateToken(42)
	if err != nil {
		t.Fatal(err)
	}

	_, err = anotherService.ValidateToken(token)

	if err == nil {
		t.Fatal("ожидали ошибку для неправильного секретного ключа")
	}
}

func TestTokenService_ValidateToken_InvalidToken(t *testing.T) {
	service := NewTokenService("test-secret")

	_, err := service.ValidateToken("invalid-token")

	if err == nil {
		t.Fatal("ожидали ошибку для неправильного токена")
	}
}

func TestTokenService_ValidateToken_ExpiredToken(t *testing.T) {
	service := NewTokenService("test-secret")

	claims := &model.TokenClaims{
		UserID: 42,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.ValidateToken(tokenString)

	if err == nil {
		t.Fatal("ожидали ошибку для просроченного токена")
	}
}
