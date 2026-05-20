package grpcdelivery

import (
	"context"
	"errors"

	betv1 "github.com/abuka13/adibet/gen/proto/bet/v1"
	commonv1 "github.com/abuka13/adibet/gen/proto/common/v1"
	"github.com/abuka13/adibet/internal/betsvc/domain"
	"github.com/abuka13/adibet/internal/betsvc/usecase"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	betv1.UnimplementedBetServiceServer
	uc *usecase.UseCase
}

func New(uc *usecase.UseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) PlaceBet(ctx context.Context, req *betv1.PlaceBetRequest) (*betv1.Bet, error) {
	stake, err := decimal.NewFromString(req.Stake)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid stake")
	}
	var sels []usecase.Selection
	for _, it := range req.Items {
		sels = append(sels, usecase.Selection{MatchID: it.MatchId, OddID: it.OddId})
	}
	bet, err := h.uc.PlaceBet(ctx, req.UserId, stake, sels)
	if err != nil {
		return nil, mapError(err)
	}
	return toBet(bet), nil
}

func (h *Handler) GetBet(ctx context.Context, req *betv1.GetBetRequest) (*betv1.Bet, error) {
	bet, err := h.uc.GetBet(ctx, req.BetId)
	if err != nil {
		return nil, mapError(err)
	}
	return toBet(bet), nil
}

func (h *Handler) GetUserBets(ctx context.Context, req *betv1.GetUserBetsRequest) (*betv1.UserBetsResponse, error) {
	page, size := pagination(req.Pagination)
	items, total, err := h.uc.ListUserBets(ctx, req.UserId, req.Status, page, size)
	if err != nil {
		return nil, mapError(err)
	}
	resp := &betv1.UserBetsResponse{PageInfo: &commonv1.PageInfo{Page: page, PageSize: size, Total: total}}
	for _, b := range items {
		resp.Bets = append(resp.Bets, toBet(&b))
	}
	return resp, nil
}

func (h *Handler) CancelBet(ctx context.Context, req *betv1.CancelBetRequest) (*betv1.Bet, error) {
	bet, err := h.uc.CancelBet(ctx, req.BetId, req.UserId)
	if err != nil {
		return nil, mapError(err)
	}
	return toBet(bet), nil
}

func (h *Handler) Leaderboard(ctx context.Context, req *betv1.LeaderboardRequest) (*betv1.LeaderboardResponse, error) {
	entries, err := h.uc.Leaderboard(ctx, req.Limit)
	if err != nil {
		return nil, mapError(err)
	}
	resp := &betv1.LeaderboardResponse{}
	for _, e := range entries {
		resp.Entries = append(resp.Entries, &betv1.LeaderboardEntry{
			UserId: e.UserID, Username: e.Username,
			TotalWon: e.TotalWon.String(), WonBets: int32(e.WonBets),
		})
	}
	return resp, nil
}

func pagination(p *commonv1.Pagination) (int32, int32) {
	page := int32(1)
	size := int32(20)
	if p != nil {
		if p.Page > 0 {
			page = p.Page
		}
		if p.PageSize > 0 {
			size = p.PageSize
		}
	}
	return page, size
}

func toBet(b *domain.Bet) *betv1.Bet {
	out := &betv1.Bet{
		Id:          b.ID,
		UserId:      b.UserID,
		TotalAmount: b.TotalAmount.String(),
		TotalOdd:    b.TotalOdd.String(),
		PossibleWin: b.PossibleWin.String(),
		Status:      b.Status,
		CreatedAt:   timestamppb.New(b.CreatedAt),
	}
	for _, it := range b.Items {
		out.Items = append(out.Items, &betv1.BetItem{
			Id: it.ID, BetId: it.BetID, MatchId: it.MatchID,
			MarketType: it.MarketType, SelectedOutcome: it.SelectedOutcome,
			OddValue: it.OddValue.String(), Result: it.Result,
		})
	}
	return out
}

func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrBetNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrInvalidStake),
		errors.Is(err, domain.ErrEmptyBet),
		errors.Is(err, domain.ErrInvalidSelection),
		errors.Is(err, domain.ErrDuplicateMatch),
		errors.Is(err, domain.ErrMatchNotBettable):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrNotOwner):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, domain.ErrCannotCancelBet):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
