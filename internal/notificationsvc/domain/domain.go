package domain

import "time"

const (
	TypeRegistration       = "registration"
	TypeBetConfirmation    = "bet_confirmation"
	TypeWinningNotification = "winning_notification"
	TypeBetLost            = "bet_lost"
	TypePasswordReset      = "password_reset"

	StatusQueued = "queued"
	StatusSent   = "sent"
	StatusFailed = "failed"
)

type Notification struct {
	ID        string
	UserID    string
	Email     string
	Type      string
	Status    string
	Subject   string
	Message   string
	CreatedAt time.Time
}

type Template struct {
	ID      string
	Name    string
	Subject string
	Body    string
}
