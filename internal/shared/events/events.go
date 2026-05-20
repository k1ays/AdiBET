package events

import "time"

const (
	SubjectUserRegistered = "user.registered"
	SubjectBetCreated     = "bet.created"
	SubjectBetWon         = "bet.won"
	SubjectBetLost        = "bet.lost"
	SubjectBetCancelled   = "bet.cancelled"
	SubjectMatchStarted   = "match.started"
	SubjectMatchFinished  = "match.finished"
	SubjectOddsUpdated    = "odds.updated"
)

type UserRegistered struct {
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

type BetCreated struct {
	BetID      string    `json:"bet_id"`
	UserID     string    `json:"user_id"`
	Stake      string    `json:"stake"`
	PossibleWin string   `json:"possible_win"`
	CreatedAt  time.Time `json:"created_at"`
}

type BetSettled struct {
	BetID     string    `json:"bet_id"`
	UserID    string    `json:"user_id"`
	Result    string    `json:"result"`
	Payout    string    `json:"payout"`
	SettledAt time.Time `json:"settled_at"`
}

type MatchStarted struct {
	MatchID   string    `json:"match_id"`
	StartedAt time.Time `json:"started_at"`
}

type MatchFinished struct {
	MatchID    string    `json:"match_id"`
	HomeScore  int32     `json:"home_score"`
	AwayScore  int32     `json:"away_score"`
	WinnerTeam string    `json:"winner_team"`
	FinishedAt time.Time `json:"finished_at"`
}

type OddsUpdated struct {
	MatchID   string    `json:"match_id"`
	UpdatedAt time.Time `json:"updated_at"`
}
