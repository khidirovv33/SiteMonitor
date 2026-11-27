package dto

import "time"

type CreateSiteRequest struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type UpdateSiteRequest struct {
	Name *string `json:"name"`
	URL  *string `json:"url"`
}

type SiteResponse struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}
