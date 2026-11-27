package dto

import "time"

type CheckResultResponse struct {
	ID             int64     `json:"id"`
	SiteID         int64     `json:"site_id"`
	SiteName       string    `json:"site_name"`
	SiteURL        string    `json:"site_url"`
	StatusCode     *int64    `json:"status_code"`
	ResponseTimeMS int64     `json:"response_time_ms"`
	ErrorMessage   *string   `json:"error_message"`
	CheckedAt      time.Time `json:"checked_at"`
}
