package model

import (
	"database/sql"
	"time"
)

type CheckResult struct {
	ID             int64
	SiteID         int64
	SiteName       string
	SiteURL        string
	StatusCode     sql.NullInt64
	ResponseTimeMS int64
	ErrorMessage   sql.NullString
	CheckedAt      time.Time
}
