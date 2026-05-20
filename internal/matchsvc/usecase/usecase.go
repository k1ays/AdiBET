package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/abuka13/adibet/internal/matchsvc/domain"
	"github.com/abuka13/adibet/internal/matchsvc/repository"
	"github.com/abuka13/adibet/internal/shared/events"
	"github.com/abuka13/adibet/internal/shared/natsbus"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

type UseCase struct {
	repo  *repository.Repository
	bus   *natsbus.Bus
	cache *redis.Client
	rng   *rand.Rand
}

func New(repo *repository.Repository, bus *natsbus.Bus, cache *redis.Client) *UseCase {
	return &UseCase{
		repo:  repo,
		bus:   bus,
		cache: cache,
		rng:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (u *UseCase) ListSports(ctx context.Context) ([]domain.Sport, error) {
	return u.repo.ListSports(ctx)
}

func (u *UseCase) ListMatches(ctx context.Context, status, sportID string, page, pageSize int32) ([]domain.Match, int64, error) {
	return u.repo.ListMatches(ctx, status, sportID, page, pageSize)
}

type MatchDetails struct {
	Match  *domain.Match
	Result *domain.MatchResult
	Odds   []domain.Odd
}

func (u *UseCase) GetMatch(ctx context.Context, id string) (*MatchDetails, error) {
	if u.cache != nil {
		if data, err := u.cache.Get(ctx, "match:"+id).Bytes(); err == nil {
			var d MatchDetails
			if err := json.Unmarshal(data, &d); err == nil {
				return &d, nil
			}
		}
	}
	m, err := u.repo.GetMatchByID(ctx, id)
	if err != nil {
		return nil, err
	}
	odds, err := u.repo.ListOddsForMatch(ctx, id)
	if err != nil {
		return nil, err
	}
	res, _ := u.repo.GetResult(ctx, id)
	details := &MatchDetails{Match: m, Result: res, Odds: odds}
	if u.cache != nil {
		data, err := json.Marshal(details)
		if err == nil {
			ttl := 10 * time.Second
			if m.Status == domain.StatusFinished {
				ttl = 5 * time.Minute
			}
			_ = u.cache.Set(ctx, "match:"+id, data, ttl).Err()
		}
	}
	return details, nil
}

func (u *UseCase) ListOdds(ctx context.Context, matchID string) ([]domain.Odd, error) {
	return u.repo.ListOddsForMatch(ctx, matchID)
}

func (u *UseCase) GetOdd(ctx context.Context, id string) (*domain.Odd, error) {
	return u.repo.GetOdd(ctx, id)
}

func (u *UseCase) UpdateOdds(ctx context.Context, odds []domain.Odd) error {
	if err := u.repo.UpsertOdds(ctx, odds); err != nil {
		return err
	}
	matched := map[string]struct{}{}
	for _, o := range odds {
		matched[o.MatchID] = struct{}{}
	}
	for mid := range matched {
		if u.cache != nil {
			_ = u.cache.Del(ctx, "match:"+mid).Err()
		}
		if u.bus != nil {
			_ = u.bus.Publish(events.SubjectOddsUpdated, events.OddsUpdated{MatchID: mid, UpdatedAt: time.Now()})
		}
	}
	return nil
}

func (u *UseCase) CreateMatch(ctx context.Context, sportID, homeTeamID, awayTeamID string, start time.Time) (*domain.Match, error) {
	m := &domain.Match{
		SportID: sportID,
		HomeTeam: domain.Team{ID: homeTeamID},
		AwayTeam: domain.Team{ID: awayTeamID},
		StartTime: start,
	}
	if err := u.repo.CreateMatch(ctx, m); err != nil {
		return nil, err
	}
	full, err := u.repo.GetMatchByID(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	if err := u.GenerateInitialOdds(ctx, full); err != nil {
		return nil, err
	}
	return full, nil
}

func (u *UseCase) CloseMatch(ctx context.Context, matchID string) (*domain.Match, error) {
	m, err := u.repo.GetMatchByID(ctx, matchID)
	if err != nil {
		return nil, err
	}
	if m.Status == domain.StatusFinished || m.Status == domain.StatusCancelled {
		return m, nil
	}
	if err := u.simulateAndFinish(ctx, m); err != nil {
		return nil, err
	}
	return u.repo.GetMatchByID(ctx, matchID)
}

func (u *UseCase) ListResults(ctx context.Context, page, pageSize int32) ([]domain.MatchResult, error) {
	return u.repo.ListResults(ctx, page, pageSize)
}

func (u *UseCase) GenerateInitialOdds(ctx context.Context, m *domain.Match) error {
	odds := generateBaseOdds(m, u.rng)
	return u.UpdateOdds(ctx, odds)
}

func (u *UseCase) RunSimulator(ctx context.Context, interval time.Duration, log func(string, ...any)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := u.tick(ctx); err != nil {
				log("simulator tick", "error", err)
			}
		}
	}
}

func (u *UseCase) tick(ctx context.Context) error {
	promoted, err := u.repo.PromoteScheduledToLive(ctx)
	if err != nil {
		return err
	}
	for _, m := range promoted {
		if u.bus != nil {
			_ = u.bus.Publish(events.SubjectMatchStarted, events.MatchStarted{
				MatchID: m.ID, StartedAt: time.Now(),
			})
		}
		if u.cache != nil {
			_ = u.cache.Del(ctx, "match:"+m.ID).Err()
		}
	}

	live, err := u.repo.ListByStatus(ctx, domain.StatusLive)
	if err != nil {
		return err
	}
	for _, m := range live {
		if err := u.simulateAndFinish(ctx, &m); err != nil {
			return err
		}
	}
	return nil
}

func (u *UseCase) simulateAndFinish(ctx context.Context, m *domain.Match) error {
	result := simulateResult(m, u.rng)
	if err := u.repo.SaveResult(ctx, result); err != nil {
		return err
	}
	var winner *string
	switch {
	case result.HomeScore > result.AwayScore:
		w := m.HomeTeam.ID
		winner = &w
	case result.AwayScore > result.HomeScore:
		w := m.AwayTeam.ID
		winner = &w
	}
	if err := u.repo.UpdateStatus(ctx, m.ID, domain.StatusFinished, winner); err != nil {
		return err
	}
	if err := u.repo.DeactivateOdds(ctx, m.ID); err != nil {
		return err
	}
	if u.cache != nil {
		_ = u.cache.Del(ctx, "match:"+m.ID).Err()
	}
	if u.bus != nil {
		winnerStr := ""
		if winner != nil {
			winnerStr = *winner
		}
		payload := events.MatchFinished{
			MatchID:    m.ID,
			HomeScore:  int32(result.HomeScore),
			AwayScore:  int32(result.AwayScore),
			WinnerTeam: winnerStr,
			FinishedAt: time.Now(),
		}
		if err := u.bus.Publish(events.SubjectMatchFinished, payload); err != nil {
			return fmt.Errorf("publish match.finished: %w", err)
		}
	}
	return nil
}

func simulateResult(m *domain.Match, rng *rand.Rand) *domain.MatchResult {
	homeAdvantage := float64(m.HomeTeam.Strength-m.AwayTeam.Strength) / 30.0
	var homeScore, awayScore int
	if m.SportName == domain.SportFootball {
		homeScore = poissonish(rng, 1.4+homeAdvantage)
		awayScore = poissonish(rng, 1.2-homeAdvantage)
	} else if m.SportName == domain.SportBasketball {
		homeScore = 80 + rng.Intn(40)
		awayScore = 80 + rng.Intn(40)
	} else if m.SportName == domain.SportTennis {
		if rng.Float64() < 0.5+homeAdvantage*0.5 {
			homeScore, awayScore = 2+rng.Intn(2), rng.Intn(2)
		} else {
			homeScore, awayScore = rng.Intn(2), 2+rng.Intn(2)
		}
	} else {
		if rng.Float64() < 0.5+homeAdvantage*0.5 {
			homeScore, awayScore = 1, 0
		} else {
			homeScore, awayScore = 0, 1
		}
	}

	res := &domain.MatchResult{MatchID: m.ID, HomeScore: homeScore, AwayScore: awayScore, CreatedAt: time.Now()}
	if m.SportName == domain.SportFootball {
		res.Football = &domain.FootballStats{
			TotalCorners:   3 + rng.Intn(13),
			TotalShots:     6 + rng.Intn(20),
			YellowCards:    rng.Intn(7),
			RedCards:       rng.Intn(2),
			PossessionHome: 30 + rng.Intn(41),
		}
		res.Football.PossessionAway = 100 - res.Football.PossessionHome
	}
	return res
}

func poissonish(rng *rand.Rand, lambda float64) int {
	if lambda <= 0 {
		lambda = 0.5
	}
	L := 1.0
	for i := 0; i < int(lambda*10); i++ {
		L *= 0.9
	}
	k := 0
	p := 1.0
	for p > L && k < 10 {
		k++
		p *= rng.Float64()
	}
	return k - 1
}

func generateBaseOdds(m *domain.Match, rng *rand.Rand) []domain.Odd {
	dec := func(v float64) decimal.Decimal {
		return decimal.NewFromFloat(v).Round(2)
	}
	base := []domain.Odd{
		{MatchID: m.ID, MarketType: domain.MarketHomeWin, Outcome: "home", OddValue: dec(1.5 + rng.Float64()*2.5), Active: true},
		{MatchID: m.ID, MarketType: domain.MarketAwayWin, Outcome: "away", OddValue: dec(1.5 + rng.Float64()*2.5), Active: true},
	}
	if m.SportName == domain.SportFootball {
		base = append(base, domain.Odd{MatchID: m.ID, MarketType: domain.MarketDraw, Outcome: "draw", OddValue: dec(2.8 + rng.Float64()*1.4), Active: true})
		base = append(base, []domain.Odd{
			{MatchID: m.ID, MarketType: domain.MarketOver25Goals, Outcome: "over", OddValue: dec(1.6 + rng.Float64()*0.8), Active: true},
			{MatchID: m.ID, MarketType: domain.MarketUnder25Goals, Outcome: "under", OddValue: dec(1.6 + rng.Float64()*0.8), Active: true},
			{MatchID: m.ID, MarketType: domain.MarketBothTeamsScore, Outcome: "yes", OddValue: dec(1.5 + rng.Float64()*0.6), Active: true},
			{MatchID: m.ID, MarketType: domain.MarketBothTeamsScore, Outcome: "no", OddValue: dec(1.7 + rng.Float64()*0.6), Active: true},
			{MatchID: m.ID, MarketType: domain.MarketOver85Corners, Outcome: "over", OddValue: dec(1.7 + rng.Float64()*0.6), Active: true},
			{MatchID: m.ID, MarketType: domain.MarketOver35Cards, Outcome: "over", OddValue: dec(1.9 + rng.Float64()*0.6), Active: true},
		}...)
	}
	return base
}
