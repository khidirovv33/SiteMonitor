package model

type UserSettings struct {
	ID                    int64
	UserID                int64
	CheckIntervalMinutes  int
	RequestTimeoutSeconds int
	NotificationsEnabled  bool
}