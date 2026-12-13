package model

import "time"

// CheckOutcome — итог проверки для фильтра истории.
type CheckOutcome string

const (
	CheckOutcomeAll     CheckOutcome = ""
	CheckOutcomeSuccess CheckOutcome = "success"
	CheckOutcomeFailed  CheckOutcome = "failed"
)

// Valid сообщает, поддерживается ли значение фильтра.
func (o CheckOutcome) Valid() bool {
	switch o {
	case CheckOutcomeAll, CheckOutcomeSuccess, CheckOutcomeFailed:
		return true
	}
	return false
}

// CheckResultFilter описывает выборку истории проверок одного пользователя.
// Нулевые значения означают «без ограничения».
type CheckResultFilter struct {
	UserID  int64
	SiteID  int64
	Outcome CheckOutcome
	Search  string    // подстрока в названии или URL сайта
	From    time.Time // проверки не раньше этого момента
	Limit   int
	Offset  int
}

// CheckResultCounts — число проверок по итогам при текущих фильтрах
// (без учёта фильтра Outcome), чтобы показывать счётчики у переключателей.
type CheckResultCounts struct {
	All     int
	Success int
	Failed  int
}

// Total возвращает число проверок для выбранного итога.
func (c CheckResultCounts) Total(outcome CheckOutcome) int {
	switch outcome {
	case CheckOutcomeSuccess:
		return c.Success
	case CheckOutcomeFailed:
		return c.Failed
	}
	return c.All
}

// CheckResultPage — одна страница истории.
type CheckResultPage struct {
	Items    []CheckResult
	Total    int
	Page     int
	PageSize int
	Counts   CheckResultCounts
}

// Successful — проверка успешна, если сайт ответил кодом 2xx/3xx без ошибки.
// То же правило используется в SQL (successSQL) и во фронтенде.
func (c CheckResult) Successful() bool {
	return c.StatusCode.Valid &&
		c.StatusCode.Int64 >= 200 &&
		c.StatusCode.Int64 < 400 &&
		(!c.ErrorMessage.Valid || c.ErrorMessage.String == "")
}
