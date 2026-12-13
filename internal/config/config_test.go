package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestValidate_RejectsShortJWTSecret(t *testing.T) {
	for _, secret := range []string{"", "short", strings.Repeat("a", MinJWTSecretLength-1)} {
		cfg := &Config{JWTSecret: secret}
		if err := cfg.Validate(); err == nil {
			t.Errorf("секрет длиной %d должен быть отклонён", len(secret))
		}
	}
}

func TestValidate_AcceptsLongJWTSecret(t *testing.T) {
	cfg := &Config{JWTSecret: strings.Repeat("a", MinJWTSecretLength)}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
}

func TestParseOrigins(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  []string
	}{
		{"пусто", "", []string{DefaultCORSOrigin}},
		{"только пробелы и запятые", " , ", []string{DefaultCORSOrigin}},
		{"один адрес", "https://monitor.example.com", []string{"https://monitor.example.com"}},
		{
			"несколько адресов",
			" https://a.example.com/ ,http://localhost:5173",
			[]string{"https://a.example.com", "http://localhost:5173"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseOrigins(tt.value); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseOrigins(%q) = %v, ожидали %v", tt.value, got, tt.want)
			}
		})
	}
}
