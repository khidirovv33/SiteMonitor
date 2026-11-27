package model

import "time"

type Notification struct {
	ID        int64
	UserID    int64
	SiteID    int64
	Message   string
	IsRead    bool
	CreatedAt time.Time
}
