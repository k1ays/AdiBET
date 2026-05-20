package domain

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

const (
	StatusScheduled = "scheduled"
	StatusLive      = "live"
	StatusFinished  = "finished"
	StatusCancelled = "cancelled"
)

const (
	MarketHomeWin       = "home_win"
	MarketDraw          = "draw"
	MarketAwayWin       = "away_win"
	MarketOver25Goals   = "over_2_5_goals"
	MarketUnder25Goals  = "under_2_5_goals"
	MarketBothTeamsScore = "both_teams_score"
	MarketOver85Corners = "over_8_5_corners"
	MarketOver35Cards   = "over_3_5_cards"
)

const (
	SportFootball   = "Football"
	SportBasketball = "Basketball"
	SportTennis     = "Tennis"
	SportUFC        = "UFC"
	SportBoxing     = "Boxing"
	SportCS2        = "CS2"
	SportDota2      = "Dota2"
)

type Sport struct {
	ID   string
	Name string
}

type Team struct {
	ID       string
	SportID  string
	Name     string
	Country  string
	Strength int
}

type Match struct {
	ID           string
	SportID      string
	SportName    string
	HomeTeam     Team
	AwayTeam     Team
	StartTime    time.Time
	Status       string
	WinnerTeamID *string
	CreatedAt    time.Time
}

type MatchResult struct {
	MatchID       string
	HomeScore     int
	AwayScore     int
	Football      *FootballStats
	CreatedAt     time.Time
}

type FootballStats struct {
	TotalCorners   int
	TotalShots     int
	YellowCards    int
	RedCards       int
	PossessionHome int
	PossessionAway int
}

type Odd struct {
	ID         string
	MatchID    string
	MarketType string
	Outcome    string
	OddValue   decimal.Decimal
	Active     bool
}

var (
	ErrMatchNotFound = errors.New("match not found")
	ErrOddNotFound   = errors.New("odd not found")
	ErrInvalidStatus = errors.New("invalid match status")
)
