package model

import (
	"database/sql"
	"time"
)

// SiteWithChecks — сайт и его последние проверки (новые первыми).
type SiteWithChecks struct {
	Site   Site
	Recent []CheckResult
}

// OverviewWindows — сырые суммы за два соседних периода из БД.
type OverviewWindows struct {
	ChecksNow       int
	SuccessNow      int
	ChecksPrev      int
	SuccessPrev     int
	AvgResponseNow  sql.NullFloat64
	AvgResponsePrev sql.NullFloat64
}

// ChartBucket — среднее время успешных ответов в одном интервале графика.
type ChartBucket struct {
	Start         time.Time
	AvgResponseMS *int64 // nil — в интервале нет успешных проверок
}

// Overview — сводка для Dashboard.
type Overview struct {
	UptimeNow     *float64 // % успешных проверок за 30 дней
	UptimePrev    *float64 // то же за предыдущие 30 дней
	ResponseNow   *int64   // средний ответ за 24 часа, мс
	ResponsePrev  *int64   // то же за предыдущие сутки
	BucketSeconds int64
	Chart         []ChartBucket
}

// Incident — серия подряд идущих неудачных проверок одного сайта.
type Incident struct {
	ID           int64 // id первой неудачной проверки
	SiteID       int64
	SiteName     string
	SiteURL      string
	StartedAt    time.Time
	EndedAt      *time.Time // nil — инцидент продолжается
	FailedChecks int
	LastError    CheckResult
}

// IncidentFilter — выборка инцидентов пользователя.
type IncidentFilter struct {
	UserID     int64
	From       time.Time // инциденты, которые шли после этого момента
	ActiveOnly bool
	Limit      int
}
