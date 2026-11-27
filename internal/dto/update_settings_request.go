package dto

type UpdateSettingsRequest struct {
	CheckIntervalMinutes  *int  `json:"check_interval_minutes"`
	RequestTimeoutSeconds *int  `json:"request_timeout_seconds"`
	NotificationsEnabled  *bool `json:"notifications_enabled"`
}