package grpcdelivery

import (
	"context"
	"errors"

	commonv1 "github.com/abuka13/adibet/gen/proto/common/v1"
	matchv1 "github.com/abuka13/adibet/gen/proto/match/v1"
	"github.com/abuka13/adibet/internal/matchsvc/domain"
	"github.com/abuka13/adibet/internal/matchsvc/usecase"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	matchv1.UnimplementedMatchServiceServer
	uc *usecase.UseCase
}

func New(uc *usecase.UseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) ListSports(ctx context.Context, _ *matchv1.ListSportsRequest) (*matchv1.ListSportsResponse, error) {
	sports, err := h.uc.ListSports(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	resp := &matchv1.ListSportsResponse{}
	for _, s := range sports {
		resp.Sports = append(resp.Sports, &matchv1.Sport{Id: s.ID, Name: s.Name})
	}
	return resp, nil
}

func (h *Handler) ListMatches(ctx context.Context, req *matchv1.ListMatchesRequest) (*matchv1.ListMatchesResponse, error) {
	page, size := pagination(req.Pagination)
	items, total, err := h.uc.ListMatches(ctx, req.Status, req.SportId, page, size)
	if err != nil {
		return nil, mapError(err)
	}
	resp := &matchv1.ListMatchesResponse{
		PageInfo: &commonv1.PageInfo{Page: page, PageSize: size, Total: total},
	}
	for _, it := range items {
		resp.Matches = append(resp.Matches, toMatch(&it))
	}
	return resp, nil
}

func (h *Handler) GetMatch(ctx context.Context, req *matchv1.GetMatchRequest) (*matchv1.MatchDetails, error) {
	d, err := h.uc.GetMatch(ctx, req.MatchId)
	if err != nil {
		return nil, mapError(err)
	}
	out := &matchv1.MatchDetails{Match: toMatch(d.Match)}
	for _, o := range d.Odds {
		out.Odds = append(out.Odds, toOdd(&o))
	}
	if d.Result != nil {
		out.Result = toResult(d.Result)
	}
	return out, nil
}

func (h *Handler) ListOddsForMatch(ctx context.Context, req *matchv1.ListOddsRequest) (*matchv1.ListOddsResponse, error) {
	odds, err := h.uc.ListOdds(ctx, req.MatchId)
	if err != nil {
		return nil, mapError(err)
	}
	resp := &matchv1.ListOddsResponse{}
	for _, o := range odds {
		resp.Odds = append(resp.Odds, toOdd(&o))
	}
	return resp, nil
}

func (h *Handler) GetOdd(ctx context.Context, req *matchv1.GetOddRequest) (*matchv1.Odd, error) {
	o, err := h.uc.GetOdd(ctx, req.OddId)
	if err != nil {
		return nil, mapError(err)
	}
	return toOdd(o), nil
}

func (h *Handler) UpdateOdds(ctx context.Context, req *matchv1.UpdateOddsRequest) (*commonv1.Empty, error) {
	var input []domain.Odd
	for _, o := range req.Odds {
		val, err := decimal.NewFromString(o.OddValue)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid odd value")
		}
		input = append(input, domain.Odd{
			ID: o.Id, MatchID: o.MatchId, MarketType: o.MarketType,
			Outcome: o.Outcome, OddValue: val, Active: o.Active,
		})
	}
	if err := h.uc.UpdateOdds(ctx, input); err != nil {
		return nil, mapError(err)
	}
	return &commonv1.Empty{}, nil
}

func (h *Handler) CreateMatch(ctx context.Context, req *matchv1.CreateMatchRequest) (*matchv1.Match, error) {
	m, err := h.uc.CreateMatch(ctx, req.SportId, req.HomeTeamId, req.AwayTeamId, req.StartTime.AsTime())
	if err != nil {
		return nil, mapError(err)
	}
	return toMatch(m), nil
}

func (h *Handler) CloseMatch(ctx context.Context, req *matchv1.CloseMatchRequest) (*matchv1.Match, error) {
	m, err := h.uc.CloseMatch(ctx, req.MatchId)
	if err != nil {
		return nil, mapError(err)
	}
	return toMatch(m), nil
}

func (h *Handler) ListResults(ctx context.Context, req *matchv1.ListResultsRequest) (*matchv1.ListResultsResponse, error) {
	page, size := pagination(req.Pagination)
	items, err := h.uc.ListResults(ctx, page, size)
	if err != nil {
		return nil, mapError(err)
	}
	resp := &matchv1.ListResultsResponse{}
	for _, it := range items {
		resp.Results = append(resp.Results, toResult(&it))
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

func toMatch(m *domain.Match) *matchv1.Match {
	out := &matchv1.Match{
		Id:        m.ID,
		SportId:   m.SportID,
		SportName: m.SportName,
		HomeTeam:  &matchv1.Team{Id: m.HomeTeam.ID, SportId: m.HomeTeam.SportID, Name: m.HomeTeam.Name, Country: m.HomeTeam.Country, Strength: int32(m.HomeTeam.Strength)},
		AwayTeam:  &matchv1.Team{Id: m.AwayTeam.ID, SportId: m.AwayTeam.SportID, Name: m.AwayTeam.Name, Country: m.AwayTeam.Country, Strength: int32(m.AwayTeam.Strength)},
		StartTime: timestamppb.New(m.StartTime),
		Status:    m.Status,
	}
	if m.WinnerTeamID != nil {
		out.WinnerTeamId = *m.WinnerTeamID
	}
	return out
}

func toOdd(o *domain.Odd) *matchv1.Odd {
	return &matchv1.Odd{
		Id: o.ID, MatchId: o.MatchID, MarketType: o.MarketType,
		Outcome: o.Outcome, OddValue: o.OddValue.String(), Active: o.Active,
	}
}

func toResult(r *domain.MatchResult) *matchv1.MatchResult {
	out := &matchv1.MatchResult{
		MatchId:   r.MatchID,
		HomeScore: int32(r.HomeScore),
		AwayScore: int32(r.AwayScore),
		CreatedAt: timestamppb.New(r.CreatedAt),
	}
	if r.Football != nil {
		out.FootballStats = &matchv1.FootballStats{
			TotalCorners:   int32(r.Football.TotalCorners),
			TotalShots:     int32(r.Football.TotalShots),
			YellowCards:    int32(r.Football.YellowCards),
			RedCards:       int32(r.Football.RedCards),
			PossessionHome: int32(r.Football.PossessionHome),
			PossessionAway: int32(r.Football.PossessionAway),
		}
	}
	return out
}

func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrMatchNotFound), errors.Is(err, domain.ErrOddNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
