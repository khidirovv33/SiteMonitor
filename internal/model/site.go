package model

import (
	"database/sql"
	"time"
)

type Site struct {
	ID          int
	UserID      int
	Name        string
	URL         string
	IsAvailable sql.NullBool
	CreatedAt   time.Time
}
