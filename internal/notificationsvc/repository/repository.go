package repository

import (
	"context"
	"errors"

	"github.com/abuka13/adibet/internal/notificationsvc/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Save(ctx context.Context, n *domain.Notification) error {
	n.ID = uuid.NewString()
	_, err := r.pool.Exec(ctx, `
		INSERT INTO notifications (id, user_id, email, type, status, subject, message, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
	`, n.ID, n.UserID, n.Email, n.Type, n.Status, n.Subject, n.Message)
	return err
}

func (r *Repository) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := r.pool.Exec(ctx, `UPDATE notifications SET status=$2 WHERE id=$1`, id, status)
	return err
}

func (r *Repository) ListByUser(ctx context.Context, userID string, page, pageSize int32) ([]domain.Notification, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id=$1`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, email, type, status, subject, message, created_at
		FROM notifications WHERE user_id=$1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.Notification
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Email, &n.Type, &n.Status, &n.Subject, &n.Message, &n.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, n)
	}
	return out, total, rows.Err()
}

func (r *Repository) FindTemplate(ctx context.Context, name string) (*domain.Template, error) {
	t := &domain.Template{Name: name}
	err := r.pool.QueryRow(ctx, `SELECT id, subject, body FROM email_templates WHERE name=$1`, name).Scan(&t.ID, &t.Subject, &t.Body)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}
