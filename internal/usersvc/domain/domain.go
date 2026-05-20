package domain

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

const (
	TxTypeDeposit  = "deposit"
	TxTypeWithdraw = "withdraw"
	TxTypeBetStake = "bet_stake"
	TxTypeBetPayout = "bet_payout"
	TxTypeRefund   = "refund"

	TxStatusCompleted = "completed"
	TxStatusFailed    = "failed"
)

type User struct {
	ID           string
	Username     string
	Email        string
	PasswordHash string
	Role         string
	CreatedAt    time.Time
}

type Wallet struct {
	ID       string
	UserID   string
	Balance  decimal.Decimal
	Currency string
}

type Transaction struct {
	ID          string
	WalletID    string
	Type        string
	Amount      decimal.Decimal
	Status      string
	ReferenceID string
	Description string
	CreatedAt   time.Time
}

type RefreshToken struct {
	ID        string
	UserID    string
	Token     string
	ExpiresAt time.Time
}

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailTaken        = errors.New("email already in use")
	ErrUsernameTaken     = errors.New("username already in use")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidAmount     = errors.New("invalid amount")
	ErrWalletNotFound    = errors.New("wallet not found")
)
