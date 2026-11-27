package dto

import "time"

type NotificationResponse struct {
	ID        int64     `json:"id"`
	SiteID    int64     `json:"site_id"`
	Message   string    `json:"message"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}
