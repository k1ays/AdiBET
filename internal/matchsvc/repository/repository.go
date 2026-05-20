package repository

import (
	"context"
	"errors"

	"github.com/abuka13/adibet/internal/matchsvc/domain"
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

func (r *Repository) ListSports(ctx context.Context) ([]domain.Sport, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name FROM sports ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Sport
	for rows.Next() {
		var s domain.Sport
		if err := rows.Scan(&s.ID, &s.Name); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repository) ListMatches(ctx context.Context, status, sportID string, page, pageSize int32) ([]domain.Match, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	args := []any{}
	where := "WHERE 1=1"
	if status != "" {
		args = append(args, status)
		where += " AND m.status = $1"
	}
	if sportID != "" {
		args = append(args, sportID)
		where += " AND m.sport_id = $" + intToString(len(args))
	}

	countQuery := "SELECT COUNT(*) FROM matches m " + where
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, pageSize, offset)
	query := `
		SELECT m.id, m.sport_id, s.name, m.start_time, m.status, m.winner_team_id, m.created_at,
		       ht.id, ht.sport_id, ht.name, COALESCE(ht.country,''), ht.strength,
		       at.id, at.sport_id, at.name, COALESCE(at.country,''), at.strength
		FROM matches m
		JOIN sports s ON s.id = m.sport_id
		JOIN teams ht ON ht.id = m.home_team_id
		JOIN teams at ON at.id = m.away_team_id
		` + where + `
		ORDER BY m.start_time ASC
		LIMIT $` + intToString(len(args)-1) + ` OFFSET $` + intToString(len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []domain.Match
	for rows.Next() {
		var m domain.Match
		var winner *string
		if err := rows.Scan(
			&m.ID, &m.SportID, &m.SportName, &m.StartTime, &m.Status, &winner, &m.CreatedAt,
			&m.HomeTeam.ID, &m.HomeTeam.SportID, &m.HomeTeam.Name, &m.HomeTeam.Country, &m.HomeTeam.Strength,
			&m.AwayTeam.ID, &m.AwayTeam.SportID, &m.AwayTeam.Name, &m.AwayTeam.Country, &m.AwayTeam.Strength,
		); err != nil {
			return nil, 0, err
		}
		m.WinnerTeamID = winner
		out = append(out, m)
	}
	return out, total, rows.Err()
}

func intToString(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	b := [20]byte{}
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func (r *Repository) GetMatchByID(ctx context.Context, id string) (*domain.Match, error) {
	m := &domain.Match{}
	var winner *string
	err := r.pool.QueryRow(ctx, `
		SELECT m.id, m.sport_id, s.name, m.start_time, m.status, m.winner_team_id, m.created_at,
		       ht.id, ht.sport_id, ht.name, COALESCE(ht.country,''), ht.strength,
		       at.id, at.sport_id, at.name, COALESCE(at.country,''), at.strength
		FROM matches m
		JOIN sports s ON s.id = m.sport_id
		JOIN teams ht ON ht.id = m.home_team_id
		JOIN teams at ON at.id = m.away_team_id
		WHERE m.id = $1
	`, id).Scan(
		&m.ID, &m.SportID, &m.SportName, &m.StartTime, &m.Status, &winner, &m.CreatedAt,
		&m.HomeTeam.ID, &m.HomeTeam.SportID, &m.HomeTeam.Name, &m.HomeTeam.Country, &m.HomeTeam.Strength,
		&m.AwayTeam.ID, &m.AwayTeam.SportID, &m.AwayTeam.Name, &m.AwayTeam.Country, &m.AwayTeam.Strength,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrMatchNotFound
	}
	if err != nil {
		return nil, err
	}
	m.WinnerTeamID = winner
	return m, nil
}

func (r *Repository) GetResult(ctx context.Context, matchID string) (*domain.MatchResult, error) {
	res := &domain.MatchResult{MatchID: matchID}
	err := r.pool.QueryRow(ctx, `
		SELECT home_score, away_score, created_at FROM match_results WHERE match_id=$1
	`, matchID).Scan(&res.HomeScore, &res.AwayScore, &res.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	fs := &domain.FootballStats{}
	err = r.pool.QueryRow(ctx, `
		SELECT total_corners, total_shots, yellow_cards, red_cards, possession_home, possession_away
		FROM football_match_stats WHERE match_id=$1
	`, matchID).Scan(&fs.TotalCorners, &fs.TotalShots, &fs.YellowCards, &fs.RedCards, &fs.PossessionHome, &fs.PossessionAway)
	if err == nil {
		res.Football = fs
	}
	return res, nil
}

func (r *Repository) ListOddsForMatch(ctx context.Context, matchID string) ([]domain.Odd, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, match_id, market_type, outcome, odd_value, active
		FROM odds WHERE match_id=$1 ORDER BY market_type, outcome
	`, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Odd
	for rows.Next() {
		var o domain.Odd
		if err := rows.Scan(&o.ID, &o.MatchID, &o.MarketType, &o.Outcome, &o.OddValue, &o.Active); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (r *Repository) GetOdd(ctx context.Context, id string) (*domain.Odd, error) {
	o := &domain.Odd{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, match_id, market_type, outcome, odd_value, active FROM odds WHERE id=$1
	`, id).Scan(&o.ID, &o.MatchID, &o.MarketType, &o.Outcome, &o.OddValue, &o.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrOddNotFound
	}
	if err != nil {
		return nil, err
	}
	return o, nil
}

func (r *Repository) UpsertOdds(ctx context.Context, odds []domain.Odd) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, o := range odds {
		if o.ID == "" {
			o.ID = uuid.NewString()
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO odds (id, match_id, market_type, outcome, odd_value, active)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (match_id, market_type, outcome)
			DO UPDATE SET odd_value = EXCLUDED.odd_value, active = EXCLUDED.active
		`, o.ID, o.MatchID, o.MarketType, o.Outcome, o.OddValue, o.Active)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *Repository) CreateMatch(ctx context.Context, m *domain.Match) error {
	m.ID = uuid.NewString()
	_, err := r.pool.Exec(ctx, `
		INSERT INTO matches (id, sport_id, home_team_id, away_team_id, start_time, status, created_at)
		VALUES ($1, $2, $3, $4, $5, 'scheduled', NOW())
	`, m.ID, m.SportID, m.HomeTeam.ID, m.AwayTeam.ID, m.StartTime)
	return err
}

func (r *Repository) UpdateStatus(ctx context.Context, matchID, status string, winnerTeamID *string) error {
	_, err := r.pool.Exec(ctx, `UPDATE matches SET status=$2, winner_team_id=$3 WHERE id=$1`, matchID, status, winnerTeamID)
	return err
}

func (r *Repository) DeactivateOdds(ctx context.Context, matchID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE odds SET active=false WHERE match_id=$1`, matchID)
	return err
}

func (r *Repository) SaveResult(ctx context.Context, res *domain.MatchResult) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO match_results (id, match_id, home_score, away_score, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (match_id) DO UPDATE SET home_score = EXCLUDED.home_score, away_score = EXCLUDED.away_score
	`, uuid.NewString(), res.MatchID, res.HomeScore, res.AwayScore)
	if err != nil {
		return err
	}

	if res.Football != nil {
		_, err = tx.Exec(ctx, `
			INSERT INTO football_match_stats (id, match_id, total_corners, total_shots, yellow_cards, red_cards, possession_home, possession_away)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (match_id) DO UPDATE SET
				total_corners = EXCLUDED.total_corners,
				total_shots = EXCLUDED.total_shots,
				yellow_cards = EXCLUDED.yellow_cards,
				red_cards = EXCLUDED.red_cards,
				possession_home = EXCLUDED.possession_home,
				possession_away = EXCLUDED.possession_away
		`, uuid.NewString(), res.MatchID, res.Football.TotalCorners, res.Football.TotalShots,
			res.Football.YellowCards, res.Football.RedCards, res.Football.PossessionHome, res.Football.PossessionAway)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *Repository) ListByStatus(ctx context.Context, status string) ([]domain.Match, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT m.id, m.sport_id, s.name, m.start_time, m.status, m.winner_team_id, m.created_at,
		       ht.id, ht.sport_id, ht.name, COALESCE(ht.country,''), ht.strength,
		       at.id, at.sport_id, at.name, COALESCE(at.country,''), at.strength
		FROM matches m
		JOIN sports s ON s.id = m.sport_id
		JOIN teams ht ON ht.id = m.home_team_id
		JOIN teams at ON at.id = m.away_team_id
		WHERE m.status = $1
		ORDER BY m.start_time ASC
	`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Match
	for rows.Next() {
		var m domain.Match
		var winner *string
		if err := rows.Scan(
			&m.ID, &m.SportID, &m.SportName, &m.StartTime, &m.Status, &winner, &m.CreatedAt,
			&m.HomeTeam.ID, &m.HomeTeam.SportID, &m.HomeTeam.Name, &m.HomeTeam.Country, &m.HomeTeam.Strength,
			&m.AwayTeam.ID, &m.AwayTeam.SportID, &m.AwayTeam.Name, &m.AwayTeam.Country, &m.AwayTeam.Strength,
		); err != nil {
			return nil, err
		}
		m.WinnerTeamID = winner
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *Repository) ListResults(ctx context.Context, page, pageSize int32) ([]domain.MatchResult, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	rows, err := r.pool.Query(ctx, `
		SELECT match_id, home_score, away_score, created_at
		FROM match_results
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.MatchResult
	for rows.Next() {
		var r domain.MatchResult
		if err := rows.Scan(&r.MatchID, &r.HomeScore, &r.AwayScore, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (r *Repository) PromoteScheduledToLive(ctx context.Context) ([]domain.Match, error) {
	rows, err := r.pool.Query(ctx, `
		UPDATE matches SET status='live'
		WHERE status='scheduled' AND start_time <= NOW()
		RETURNING id
	`)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	var matches []domain.Match
	for _, id := range ids {
		m, err := r.GetMatchByID(ctx, id)
		if err == nil && m != nil {
			matches = append(matches, *m)
		}
	}
	return matches, nil
}

func (r *Repository) MarketByID(ctx context.Context, oddID string) (string, string, decimal.Decimal, error) {
	var market, outcome string
	var value decimal.Decimal
	err := r.pool.QueryRow(ctx, `SELECT market_type, outcome, odd_value FROM odds WHERE id=$1`, oddID).Scan(&market, &outcome, &value)
	return market, outcome, value, err
}

func (r *Repository) CountActive(ctx context.Context) (int64, error) {
	var n int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM matches WHERE status IN ('scheduled','live')`).Scan(&n)
	return n, err
}
