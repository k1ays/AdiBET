package repository

import (
	"context"
	"errors"
	"time"

	"github.com/abuka13/adibet/internal/usersvc/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) CreateUserAndWallet(ctx context.Context, u *domain.User, w *domain.Wallet) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	u.ID = uuid.NewString()
	u.CreatedAt = time.Now().UTC()

	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, username, email, password_hash, role, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, u.ID, u.Username, u.Email, u.PasswordHash, u.Role, u.CreatedAt)
	if err != nil {
		return mapUserConflict(err)
	}

	w.ID = uuid.NewString()
	w.UserID = u.ID
	if w.Currency == "" {
		w.Currency = "USD"
	}
	if w.Balance.IsZero() {
		w.Balance = decimal.NewFromInt(0)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO wallets (id, user_id, balance, currency)
		VALUES ($1, $2, $3, $4)
	`, w.ID, w.UserID, w.Balance, w.Currency)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func mapUserConflict(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if contains(msg, "users_email_key") {
		return domain.ErrEmailTaken
	}
	if contains(msg, "users_username_key") {
		return domain.ErrUsernameTaken
	}
	return err
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	u := &domain.User{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, username, email, password_hash, role, created_at
		FROM users WHERE email=$1
	`, email).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *Repository) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	u := &domain.User{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, username, email, password_hash, role, created_at
		FROM users WHERE id=$1
	`, id).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *Repository) GetWalletByUser(ctx context.Context, userID string) (*domain.Wallet, error) {
	w := &domain.Wallet{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, balance, currency FROM wallets WHERE user_id=$1
	`, userID).Scan(&w.ID, &w.UserID, &w.Balance, &w.Currency)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrWalletNotFound
	}
	if err != nil {
		return nil, err
	}
	return w, nil
}

type MoneyOp struct {
	UserID      string
	Amount      decimal.Decimal
	Type        string
	ReferenceID string
	Description string
	AllowNegative bool
}

func (r *Repository) ApplyMoneyOp(ctx context.Context, op MoneyOp) (*domain.Wallet, *domain.Transaction, error) {
	if op.Amount.LessThanOrEqual(decimal.Zero) {
		return nil, nil, domain.ErrInvalidAmount
	}

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	w := &domain.Wallet{}
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, balance, currency FROM wallets WHERE user_id=$1 FOR UPDATE
	`, op.UserID).Scan(&w.ID, &w.UserID, &w.Balance, &w.Currency)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, domain.ErrWalletNotFound
	}
	if err != nil {
		return nil, nil, err
	}

	delta := op.Amount
	switch op.Type {
	case domain.TxTypeWithdraw, domain.TxTypeBetStake:
		delta = op.Amount.Neg()
	}

	newBalance := w.Balance.Add(delta)
	if newBalance.LessThan(decimal.Zero) && !op.AllowNegative {
		return nil, nil, domain.ErrInsufficientFunds
	}

	_, err = tx.Exec(ctx, `UPDATE wallets SET balance=$1 WHERE id=$2`, newBalance, w.ID)
	if err != nil {
		return nil, nil, err
	}
	w.Balance = newBalance

	t := &domain.Transaction{
		ID:          uuid.NewString(),
		WalletID:    w.ID,
		Type:        op.Type,
		Amount:      op.Amount,
		Status:      domain.TxStatusCompleted,
		ReferenceID: op.ReferenceID,
		Description: op.Description,
		CreatedAt:   time.Now().UTC(),
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO transactions (id, wallet_id, type, amount, status, reference_id, description, created_at)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6,'')::uuid, $7, $8)
	`, t.ID, t.WalletID, t.Type, t.Amount, t.Status, t.ReferenceID, t.Description, t.CreatedAt)
	if err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}
	return w, t, nil
}

func (r *Repository) ListTransactions(ctx context.Context, userID string, page, pageSize int32) ([]domain.Transaction, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var total int64
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM transactions t
		JOIN wallets w ON w.id = t.wallet_id
		WHERE w.user_id = $1
	`, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT t.id, t.wallet_id, t.type, t.amount, t.status, COALESCE(t.reference_id::text,''), COALESCE(t.description,''), t.created_at
		FROM transactions t
		JOIN wallets w ON w.id = t.wallet_id
		WHERE w.user_id = $1
		ORDER BY t.created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []domain.Transaction
	for rows.Next() {
		var t domain.Transaction
		if err := rows.Scan(&t.ID, &t.WalletID, &t.Type, &t.Amount, &t.Status, &t.ReferenceID, &t.Description, &t.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, t)
	}
	return items, total, rows.Err()
}

func (r *Repository) SaveRefreshToken(ctx context.Context, rt *domain.RefreshToken) error {
	rt.ID = uuid.NewString()
	_, err := r.pool.Exec(ctx, `
		INSERT INTO refresh_tokens (id, user_id, token, expires_at)
		VALUES ($1, $2, $3, $4)
	`, rt.ID, rt.UserID, rt.Token, rt.ExpiresAt)
	return err
}

func (r *Repository) FindRefreshToken(ctx context.Context, token string) (*domain.RefreshToken, error) {
	rt := &domain.RefreshToken{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, token, expires_at FROM refresh_tokens WHERE token=$1
	`, token).Scan(&rt.ID, &rt.UserID, &rt.Token, &rt.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("refresh token not found")
	}
	if err != nil {
		return nil, err
	}
	return rt, nil
}

func (r *Repository) DeleteRefreshToken(ctx context.Context, token string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE token=$1`, token)
	return err
}
