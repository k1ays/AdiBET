package usecase

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/abuka13/adibet/internal/betsvc/domain"
	"github.com/abuka13/adibet/internal/betsvc/repository"
	matchv1 "github.com/abuka13/adibet/gen/proto/match/v1"
	userv1 "github.com/abuka13/adibet/gen/proto/user/v1"
	"github.com/abuka13/adibet/internal/shared/events"
	"github.com/abuka13/adibet/internal/shared/metrics"
	"github.com/abuka13/adibet/internal/shared/natsbus"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

type UseCase struct {
	repo    *repository.Repository
	bus     *natsbus.Bus
	cache   *redis.Client
	user    userv1.UserServiceClient
	match   matchv1.MatchServiceClient
	metrics *metrics.Registry
	log     *slog.Logger
}

func New(repo *repository.Repository, bus *natsbus.Bus, cache *redis.Client, user userv1.UserServiceClient, match matchv1.MatchServiceClient, m *metrics.Registry, log *slog.Logger) *UseCase {
	return &UseCase{repo: repo, bus: bus, cache: cache, user: user, match: match, metrics: m, log: log}
}

type Selection struct {
	MatchID string
	OddID   string
}

func (u *UseCase) PlaceBet(ctx context.Context, userID string, stake decimal.Decimal, selections []Selection) (*domain.Bet, error) {
	if stake.LessThanOrEqual(decimal.Zero) {
		return nil, domain.ErrInvalidStake
	}
	if len(selections) == 0 {
		return nil, domain.ErrEmptyBet
	}

	seen := map[string]struct{}{}
	totalOdd := decimal.NewFromInt(1)
	var items []domain.BetItem

	for _, s := range selections {
		if _, ok := seen[s.MatchID]; ok {
			return nil, domain.ErrDuplicateMatch
		}
		seen[s.MatchID] = struct{}{}

		odd, err := u.match.GetOdd(ctx, &matchv1.GetOddRequest{OddId: s.OddID})
		if err != nil {
			return nil, errors.Join(domain.ErrInvalidSelection, err)
		}
		if !odd.Active || odd.MatchId != s.MatchID {
			return nil, domain.ErrInvalidSelection
		}
		matchInfo, err := u.match.GetMatch(ctx, &matchv1.GetMatchRequest{MatchId: s.MatchID})
		if err != nil {
			return nil, errors.Join(domain.ErrInvalidSelection, err)
		}
		if matchInfo.Match.Status != "scheduled" && matchInfo.Match.Status != "live" {
			return nil, domain.ErrMatchNotBettable
		}
		oddDec, err := decimal.NewFromString(odd.OddValue)
		if err != nil {
			return nil, domain.ErrInvalidSelection
		}
		totalOdd = totalOdd.Mul(oddDec)
		items = append(items, domain.BetItem{
			MatchID:         s.MatchID,
			MarketType:      odd.MarketType,
			SelectedOutcome: odd.Outcome,
			OddValue:        oddDec,
			Result:          domain.ItemResultPending,
		})
	}

	totalOdd = totalOdd.Round(4)
	possibleWin := stake.Mul(totalOdd).Round(2)

	if _, err := u.user.Withdraw(ctx, &userv1.MoneyOpRequest{
		UserId: userID, Amount: stake.String(),
		Description: "bet stake",
	}); err != nil {
		return nil, err
	}

	bet := &domain.Bet{
		UserID: userID, TotalAmount: stake, TotalOdd: totalOdd,
		PossibleWin: possibleWin, Status: domain.BetStatusPending, Items: items,
	}
	if err := u.repo.CreateBet(ctx, bet); err != nil {
		_, _ = u.user.Credit(ctx, &userv1.MoneyOpRequest{
			UserId: userID, Amount: stake.String(),
			ReferenceId: "", Description: "refund - bet creation failed",
		})
		return nil, err
	}

	if u.metrics != nil {
		u.metrics.BetsPlaced.Inc()
	}
	if u.bus != nil {
		_ = u.bus.Publish(events.SubjectBetCreated, events.BetCreated{
			BetID: bet.ID, UserID: userID, Stake: stake.String(),
			PossibleWin: possibleWin.String(), CreatedAt: time.Now(),
		})
	}
	return u.repo.GetBet(ctx, bet.ID)
}

func (u *UseCase) GetBet(ctx context.Context, id string) (*domain.Bet, error) {
	return u.repo.GetBet(ctx, id)
}

func (u *UseCase) ListUserBets(ctx context.Context, userID, status string, page, pageSize int32) ([]domain.Bet, int64, error) {
	return u.repo.ListUserBets(ctx, userID, status, page, pageSize)
}

func (u *UseCase) CancelBet(ctx context.Context, betID, userID string) (*domain.Bet, error) {
	b, err := u.repo.GetBet(ctx, betID)
	if err != nil {
		return nil, err
	}
	if b.UserID != userID {
		return nil, domain.ErrNotOwner
	}
	if b.Status != domain.BetStatusPending {
		return nil, domain.ErrCannotCancelBet
	}

	cancelled, err := u.repo.CancelBet(ctx, betID, userID)
	if err != nil {
		return nil, err
	}
	if _, err := u.user.Credit(ctx, &userv1.MoneyOpRequest{
		UserId: userID, Amount: b.TotalAmount.String(),
		ReferenceId: b.ID, Description: "bet cancel refund",
	}); err != nil {
		u.log.Error("refund failed", "bet_id", betID, "error", err)
	}
	if u.bus != nil {
		_ = u.bus.Publish(events.SubjectBetCancelled, events.BetSettled{
			BetID: b.ID, UserID: userID, Result: "cancelled",
			Payout: b.TotalAmount.String(), SettledAt: time.Now(),
		})
	}
	return cancelled, nil
}

func (u *UseCase) SettleMatch(ctx context.Context, matchID string, evt events.MatchFinished) error {
	bets, err := u.repo.ListPending(ctx, matchID)
	if err != nil {
		return err
	}
	if len(bets) == 0 {
		return nil
	}

	details, err := u.match.GetMatch(ctx, &matchv1.GetMatchRequest{MatchId: matchID})
	if err != nil {
		return err
	}

	for _, b := range bets {
		if err := u.settleSingleBet(ctx, b, matchID, evt, details); err != nil {
			u.log.Error("settle bet", "bet_id", b.ID, "error", err)
		}
	}
	return nil
}

func (u *UseCase) settleSingleBet(ctx context.Context, b domain.Bet, matchID string, evt events.MatchFinished, details *matchv1.MatchDetails) error {
	updatedItems := make([]domain.BetItem, 0, len(b.Items))
	allFinal := true
	allWon := true

	for _, it := range b.Items {
		if it.MatchID == matchID {
			won := evaluateSelection(it, evt, details)
			if won {
				it.Result = domain.ItemResultWon
			} else {
				it.Result = domain.ItemResultLost
				allWon = false
			}
		}
		if it.Result == domain.ItemResultPending {
			allFinal = false
		}
		if it.Result == domain.ItemResultLost {
			allWon = false
		}
		updatedItems = append(updatedItems, it)
	}

	newStatus := b.Status
	payout := decimal.Zero
	if allFinal {
		if allWon {
			newStatus = domain.BetStatusWon
			payout = b.PossibleWin
		} else {
			newStatus = domain.BetStatusLost
		}
	}

	b.Status = newStatus
	if err := u.repo.UpdateBetAndItems(ctx, &b, updatedItems); err != nil {
		return err
	}

	if newStatus == domain.BetStatusWon {
		if _, err := u.user.Credit(ctx, &userv1.MoneyOpRequest{
			UserId: b.UserID, Amount: payout.String(),
			ReferenceId: b.ID, Description: "bet payout",
		}); err != nil {
			return err
		}
		if err := u.repo.CreatePayout(ctx, b.ID, payout); err != nil {
			return err
		}
		if u.bus != nil {
			_ = u.bus.Publish(events.SubjectBetWon, events.BetSettled{
				BetID: b.ID, UserID: b.UserID, Result: "won",
				Payout: payout.String(), SettledAt: time.Now(),
			})
		}
		if u.metrics != nil {
			u.metrics.BetsSettled.WithLabelValues("won").Inc()
		}
	} else if newStatus == domain.BetStatusLost {
		if u.bus != nil {
			_ = u.bus.Publish(events.SubjectBetLost, events.BetSettled{
				BetID: b.ID, UserID: b.UserID, Result: "lost",
				Payout: "0", SettledAt: time.Now(),
			})
		}
		if u.metrics != nil {
			u.metrics.BetsSettled.WithLabelValues("lost").Inc()
		}
	}
	return nil
}

func evaluateSelection(it domain.BetItem, evt events.MatchFinished, details *matchv1.MatchDetails) bool {
	switch it.MarketType {
	case "home_win":
		return evt.HomeScore > evt.AwayScore
	case "away_win":
		return evt.AwayScore > evt.HomeScore
	case "draw":
		return evt.HomeScore == evt.AwayScore
	case "over_2_5_goals":
		return (evt.HomeScore + evt.AwayScore) > 2
	case "under_2_5_goals":
		return (evt.HomeScore + evt.AwayScore) <= 2
	case "both_teams_score":
		bts := evt.HomeScore > 0 && evt.AwayScore > 0
		if it.SelectedOutcome == "yes" {
			return bts
		}
		return !bts
	case "over_8_5_corners":
		if details.Result != nil && details.Result.FootballStats != nil {
			return details.Result.FootballStats.TotalCorners > 8
		}
		return false
	case "over_3_5_cards":
		if details.Result != nil && details.Result.FootballStats != nil {
			return (details.Result.FootballStats.YellowCards + details.Result.FootballStats.RedCards) > 3
		}
		return false
	}
	return false
}

func (u *UseCase) Leaderboard(ctx context.Context, limit int32) ([]domain.LeaderboardEntry, error) {
	entries, err := u.repo.Leaderboard(ctx, limit)
	if err != nil {
		return nil, err
	}
	for i := range entries {
		profile, err := u.user.GetProfile(ctx, &userv1.GetProfileRequest{UserId: entries[i].UserID})
		if err == nil {
			entries[i].Username = profile.Username
		}
	}
	return entries, nil
}
