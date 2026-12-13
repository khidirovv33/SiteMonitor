package dto

import "time"

// SiteStatusResponse — сайт и его последние проверки (новые первыми).
type SiteStatusResponse struct {
	Site   SiteResponse          `json:"site"`
	Recent []CheckResultResponse `json:"recent"`
}

type ComparisonFloat struct {
	Current  *float64 `json:"current"`
	Previous *float64 `json:"previous"`
}

type ComparisonInt struct {
	Current  *int64 `json:"current"`
	Previous *int64 `json:"previous"`
}

type ChartPointResponse struct {
	Time          time.Time `json:"time"`
	AvgResponseMS *int64    `json:"avg_response_ms"`
}

// OverviewResponse — сводка для Dashboard.
type OverviewResponse struct {
	Uptime        ComparisonFloat      `json:"uptime"`
	Response      ComparisonInt        `json:"response"`
	BucketSeconds int64                `json:"bucket_seconds"`
	Chart         []ChartPointResponse `json:"chart"`
}

type IncidentResponse struct {
	ID           int64               `json:"id"`
	SiteID       int64               `json:"site_id"`
	SiteName     string              `json:"site_name"`
	SiteURL      string              `json:"site_url"`
	StartedAt    time.Time           `json:"started_at"`
	EndedAt      *time.Time          `json:"ended_at"`
	FailedChecks int                 `json:"failed_checks"`
	LastError    CheckResultResponse `json:"last_error"`
}
