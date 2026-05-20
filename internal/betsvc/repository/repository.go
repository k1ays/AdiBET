package repository

import (
	"context"
	"errors"

	"github.com/abuka13/adibet/internal/betsvc/domain"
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

func (r *Repository) CreateBet(ctx context.Context, b *domain.Bet) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	b.ID = uuid.NewString()
	_, err = tx.Exec(ctx, `
		INSERT INTO bets (id, user_id, total_amount, total_odd, possible_win, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
	`, b.ID, b.UserID, b.TotalAmount, b.TotalOdd, b.PossibleWin, b.Status)
	if err != nil {
		return err
	}
	for i := range b.Items {
		it := &b.Items[i]
		it.ID = uuid.NewString()
		it.BetID = b.ID
		_, err = tx.Exec(ctx, `
			INSERT INTO bet_items (id, bet_id, match_id, market_type, selected_outcome, odd_value, result)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, it.ID, it.BetID, it.MatchID, it.MarketType, it.SelectedOutcome, it.OddValue, it.Result)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *Repository) GetBet(ctx context.Context, id string) (*domain.Bet, error) {
	b := &domain.Bet{ID: id}
	err := r.pool.QueryRow(ctx, `
		SELECT user_id, total_amount, total_odd, possible_win, status, created_at
		FROM bets WHERE id=$1
	`, id).Scan(&b.UserID, &b.TotalAmount, &b.TotalOdd, &b.PossibleWin, &b.Status, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrBetNotFound
	}
	if err != nil {
		return nil, err
	}
	items, err := r.listItems(ctx, id)
	if err != nil {
		return nil, err
	}
	b.Items = items
	return b, nil
}

func (r *Repository) listItems(ctx context.Context, betID string) ([]domain.BetItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, bet_id, match_id, market_type, selected_outcome, odd_value, result
		FROM bet_items WHERE bet_id=$1
	`, betID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.BetItem
	for rows.Next() {
		var it domain.BetItem
		if err := rows.Scan(&it.ID, &it.BetID, &it.MatchID, &it.MarketType, &it.SelectedOutcome, &it.OddValue, &it.Result); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (r *Repository) ListUserBets(ctx context.Context, userID, status string, page, pageSize int32) ([]domain.Bet, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	args := []any{userID}
	where := "WHERE user_id = $1"
	if status != "" {
		args = append(args, status)
		where += " AND status = $2"
	}

	var total int64
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM bets "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, pageSize, offset)
	lp := len(args)
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, total_amount, total_odd, possible_win, status, created_at
		FROM bets `+where+`
		ORDER BY created_at DESC
		LIMIT $`+itoa(lp-1)+` OFFSET $`+itoa(lp), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.Bet
	for rows.Next() {
		var b domain.Bet
		if err := rows.Scan(&b.ID, &b.UserID, &b.TotalAmount, &b.TotalOdd, &b.PossibleWin, &b.Status, &b.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	for i := range out {
		items, err := r.listItems(ctx, out[i].ID)
		if err != nil {
			return nil, 0, err
		}
		out[i].Items = items
	}
	return out, total, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	b := [12]byte{}
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func (r *Repository) ListPending(ctx context.Context, matchID string) ([]domain.Bet, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT b.id, b.user_id, b.total_amount, b.total_odd, b.possible_win, b.status, b.created_at
		FROM bets b
		JOIN bet_items i ON i.bet_id = b.id
		WHERE b.status = 'pending' AND i.match_id = $1
	`, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Bet
	for rows.Next() {
		var b domain.Bet
		if err := rows.Scan(&b.ID, &b.UserID, &b.TotalAmount, &b.TotalOdd, &b.PossibleWin, &b.Status, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		items, err := r.listItems(ctx, out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Items = items
	}
	return out, nil
}

func (r *Repository) UpdateBetAndItems(ctx context.Context, bet *domain.Bet, items []domain.BetItem) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `UPDATE bets SET status=$2 WHERE id=$1`, bet.ID, bet.Status)
	if err != nil {
		return err
	}
	for _, it := range items {
		_, err = tx.Exec(ctx, `UPDATE bet_items SET result=$2 WHERE id=$1`, it.ID, it.Result)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *Repository) CreatePayout(ctx context.Context, betID string, amount decimal.Decimal) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO payouts (id, bet_id, amount, paid_at)
		VALUES ($1, $2, $3, NOW())
	`, uuid.NewString(), betID, amount)
	return err
}

func (r *Repository) CancelBet(ctx context.Context, betID, userID string) (*domain.Bet, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	b := &domain.Bet{ID: betID}
	err = tx.QueryRow(ctx, `
		SELECT user_id, total_amount, total_odd, possible_win, status, created_at
		FROM bets WHERE id=$1 FOR UPDATE
	`, betID).Scan(&b.UserID, &b.TotalAmount, &b.TotalOdd, &b.PossibleWin, &b.Status, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrBetNotFound
	}
	if err != nil {
		return nil, err
	}
	if b.UserID != userID {
		return nil, domain.ErrNotOwner
	}
	if b.Status != domain.BetStatusPending {
		return nil, domain.ErrCannotCancelBet
	}
	_, err = tx.Exec(ctx, `UPDATE bets SET status='cancelled' WHERE id=$1`, betID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetBet(ctx, betID)
}

func (r *Repository) Leaderboard(ctx context.Context, limit int32) ([]domain.LeaderboardEntry, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	rows, err := r.pool.Query(ctx, `
		SELECT b.user_id, COALESCE(SUM(p.amount), 0)::numeric, COUNT(DISTINCT b.id) AS won_bets
		FROM bets b
		JOIN payouts p ON p.bet_id = b.id
		WHERE b.status = 'won'
		GROUP BY b.user_id
		ORDER BY COALESCE(SUM(p.amount),0) DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.LeaderboardEntry
	for rows.Next() {
		var e domain.LeaderboardEntry
		if err := rows.Scan(&e.UserID, &e.TotalWon, &e.WonBets); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
