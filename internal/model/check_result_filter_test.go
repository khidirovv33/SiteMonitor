package model

import (
	"database/sql"
	"testing"
)

func TestCheckResult_Successful(t *testing.T) {
	code := func(c int64) sql.NullInt64 { return sql.NullInt64{Int64: c, Valid: true} }
	message := func(m string) sql.NullString { return sql.NullString{String: m, Valid: true} }

	cases := []struct {
		name   string
		result CheckResult
		want   bool
	}{
		{"200", CheckResult{StatusCode: code(200)}, true},
		{"301", CheckResult{StatusCode: code(301)}, true},
		{"empty error", CheckResult{StatusCode: code(200), ErrorMessage: message("")}, true},
		{"404", CheckResult{StatusCode: code(404)}, false},
		{"500", CheckResult{StatusCode: code(500)}, false},
		{"no status", CheckResult{}, false},
		{"200 with error", CheckResult{StatusCode: code(200), ErrorMessage: message("timeout")}, false},
	}

	for _, tc := range cases {
		if got := tc.result.Successful(); got != tc.want {
			t.Errorf("%s: ожидали %v, получили %v", tc.name, tc.want, got)
		}
	}
}

func TestCheckOutcome_Valid(t *testing.T) {
	for _, outcome := range []CheckOutcome{CheckOutcomeAll, CheckOutcomeSuccess, CheckOutcomeFailed} {
		if !outcome.Valid() {
			t.Errorf("%q должен быть допустимым", outcome)
		}
	}
	if CheckOutcome("maybe").Valid() {
		t.Error("\"maybe\" не должен быть допустимым")
	}
}
