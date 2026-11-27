package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/dto"
	"sitemonitor/internal/model"
)

type UserHandler struct {
	service UserService
}

func NewUserHandler(s UserService) *UserHandler {
	return &UserHandler{
		service: s,
	}
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request dto.RegisterRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}
	if request.Email == "" || request.Password == "" {
		http.Error(w, "Email и пароль обязательны", http.StatusBadRequest)
		return
	}

	input := model.RegisterInput{
		Email:    request.Email,
		Password: request.Password,
	}

	err = h.service.Create(r.Context(), &input)
	if err != nil {
		if errors.Is(err, apperrors.ErrEmailAlreadyExists) {
			http.Error(w, "Пользователь с таким email уже существует", http.StatusConflict)
			return
		}

		log.Printf("Ошибка регистрации пользователя: %v", err)
		http.Error(w, "Не удалось создать пользователя", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(dto.RegisterResponse{
		Message: "Пользователь успешно зарегистрирован",
	})
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var request dto.LoginRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	input := model.LoginInput{
		Email:    request.Email,
		Password: request.Password,
	}

	user, tokenString, err := h.service.Login(r.Context(), &input)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidCredentials) {
			http.Error(w, "Неверные учетные данные", http.StatusUnauthorized)
			return
		}

		log.Printf("Ошибка авторизации: %v", err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	response := dto.LoginResponse{
		Message: "Авторизация успешна",
		User: dto.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
		},
		Token: tokenString,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(response)
}
