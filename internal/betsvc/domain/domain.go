package domain

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

const (
	BetStatusPending   = "pending"
	BetStatusWon       = "won"
	BetStatusLost      = "lost"
	BetStatusCancelled = "cancelled"

	ItemResultPending = "pending"
	ItemResultWon     = "won"
	ItemResultLost    = "lost"
	ItemResultVoid    = "void"
)

type Bet struct {
	ID          string
	UserID      string
	TotalAmount decimal.Decimal
	TotalOdd    decimal.Decimal
	PossibleWin decimal.Decimal
	Status      string
	CreatedAt   time.Time
	Items       []BetItem
}

type BetItem struct {
	ID              string
	BetID           string
	MatchID         string
	MarketType      string
	SelectedOutcome string
	OddValue        decimal.Decimal
	Result          string
}

type Payout struct {
	ID     string
	BetID  string
	Amount decimal.Decimal
	PaidAt time.Time
}

type LeaderboardEntry struct {
	UserID   string
	Username string
	TotalWon decimal.Decimal
	WonBets  int
}

var (
	ErrBetNotFound       = errors.New("bet not found")
	ErrInvalidStake      = errors.New("invalid stake")
	ErrEmptyBet          = errors.New("bet has no selections")
	ErrInvalidSelection  = errors.New("invalid selection")
	ErrMatchNotBettable  = errors.New("match no longer accepts bets")
	ErrNotOwner          = errors.New("not bet owner")
	ErrCannotCancelBet   = errors.New("bet cannot be cancelled")
	ErrDuplicateMatch    = errors.New("duplicate match in bet items")
)
