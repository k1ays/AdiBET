package handlers

import (
	"net/http"
	"time"

	commonv1 "github.com/abuka13/adibet/gen/proto/common/v1"
	matchv1 "github.com/abuka13/adibet/gen/proto/match/v1"
	"github.com/abuka13/adibet/internal/shared/httputil"
	"github.com/go-chi/chi/v5"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type MatchHandler struct {
	matches matchv1.MatchServiceClient
}

func NewMatch(matches matchv1.MatchServiceClient) *MatchHandler {
	return &MatchHandler{matches: matches}
}

type sportDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type teamDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Country  string `json:"country"`
	Strength int32  `json:"strength"`
}

type oddDTO struct {
	ID         string `json:"id"`
	MatchID    string `json:"match_id"`
	MarketType string `json:"market_type"`
	Outcome    string `json:"outcome"`
	OddValue   string `json:"odd_value"`
	Active     bool   `json:"active"`
}

type matchDTO struct {
	ID           string  `json:"id"`
	SportID      string  `json:"sport_id"`
	SportName    string  `json:"sport_name"`
	HomeTeam     teamDTO `json:"home_team"`
	AwayTeam     teamDTO `json:"away_team"`
	StartTime    string  `json:"start_time"`
	Status       string  `json:"status"`
	WinnerTeamID string  `json:"winner_team_id,omitempty"`
}

type matchDetailsDTO struct {
	Match  matchDTO  `json:"match"`
	Result *resultDTO `json:"result,omitempty"`
	Odds   []oddDTO  `json:"odds"`
}

type resultDTO struct {
	HomeScore int32        `json:"home_score"`
	AwayScore int32        `json:"away_score"`
	Football  *footballDTO `json:"football,omitempty"`
}

type footballDTO struct {
	TotalCorners   int32 `json:"total_corners"`
	TotalShots     int32 `json:"total_shots"`
	YellowCards    int32 `json:"yellow_cards"`
	RedCards       int32 `json:"red_cards"`
	PossessionHome int32 `json:"possession_home"`
	PossessionAway int32 `json:"possession_away"`
}

func (h *MatchHandler) ListSports(w http.ResponseWriter, r *http.Request) {
	resp, err := h.matches.ListSports(r.Context(), &matchv1.ListSportsRequest{})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	out := []sportDTO{}
	for _, s := range resp.Sports {
		out = append(out, sportDTO{ID: s.Id, Name: s.Name})
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (h *MatchHandler) ListMatches(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := parseInt(q.Get("page"), 1)
	size := parseInt(q.Get("page_size"), 20)
	resp, err := h.matches.ListMatches(r.Context(), &matchv1.ListMatchesRequest{
		Status: q.Get("status"), SportId: q.Get("sport_id"),
		Pagination: &commonv1.Pagination{Page: int32(page), PageSize: int32(size)},
	})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	items := []matchDTO{}
	for _, m := range resp.Matches {
		items = append(items, toMatchDTO(m))
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"items":     items,
		"page":      resp.PageInfo.Page,
		"page_size": resp.PageInfo.PageSize,
		"total":     resp.PageInfo.Total,
	})
}

func (h *MatchHandler) GetMatch(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	resp, err := h.matches.GetMatch(r.Context(), &matchv1.GetMatchRequest{MatchId: id})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	out := matchDetailsDTO{Match: toMatchDTO(resp.Match), Odds: toOddsDTO(resp.Odds)}
	if resp.Result != nil {
		out.Result = &resultDTO{HomeScore: resp.Result.HomeScore, AwayScore: resp.Result.AwayScore}
		if fs := resp.Result.FootballStats; fs != nil {
			out.Result.Football = &footballDTO{
				TotalCorners: fs.TotalCorners, TotalShots: fs.TotalShots,
				YellowCards: fs.YellowCards, RedCards: fs.RedCards,
				PossessionHome: fs.PossessionHome, PossessionAway: fs.PossessionAway,
			}
		}
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (h *MatchHandler) GetOdds(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	resp, err := h.matches.ListOddsForMatch(r.Context(), &matchv1.ListOddsRequest{MatchId: id})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toOddsDTO(resp.Odds))
}

type createMatchRequest struct {
	SportID    string    `json:"sport_id"`
	HomeTeamID string    `json:"home_team_id"`
	AwayTeamID string    `json:"away_team_id"`
	StartTime  time.Time `json:"start_time"`
}

func (h *MatchHandler) CreateMatch(w http.ResponseWriter, r *http.Request) {
	var req createMatchRequest
	if err := httputil.ReadJSON(r, &req); err != nil {
		httputil.WriteError(w, err)
		return
	}
	resp, err := h.matches.CreateMatch(r.Context(), &matchv1.CreateMatchRequest{
		SportId: req.SportID, HomeTeamId: req.HomeTeamID, AwayTeamId: req.AwayTeamID,
		StartTime: timestamppb.New(req.StartTime),
	})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, toMatchDTO(resp))
}

func (h *MatchHandler) CloseMatch(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	resp, err := h.matches.CloseMatch(r.Context(), &matchv1.CloseMatchRequest{MatchId: id})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toMatchDTO(resp))
}

type updateOddsRequest struct {
	Odds []oddInput `json:"odds"`
}
type oddInput struct {
	ID         string `json:"id"`
	MatchID    string `json:"match_id"`
	MarketType string `json:"market_type"`
	Outcome    string `json:"outcome"`
	OddValue   string `json:"odd_value"`
	Active     bool   `json:"active"`
}

func (h *MatchHandler) UpdateOdds(w http.ResponseWriter, r *http.Request) {
	var req updateOddsRequest
	if err := httputil.ReadJSON(r, &req); err != nil {
		httputil.WriteError(w, err)
		return
	}
	var odds []*matchv1.Odd
	for _, o := range req.Odds {
		odds = append(odds, &matchv1.Odd{
			Id: o.ID, MatchId: o.MatchID, MarketType: o.MarketType,
			Outcome: o.Outcome, OddValue: o.OddValue, Active: o.Active,
		})
	}
	if _, err := h.matches.UpdateOdds(r.Context(), &matchv1.UpdateOddsRequest{Odds: odds}); err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func toMatchDTO(m *matchv1.Match) matchDTO {
	return matchDTO{
		ID: m.Id, SportID: m.SportId, SportName: m.SportName,
		HomeTeam: teamDTO{ID: m.HomeTeam.Id, Name: m.HomeTeam.Name, Country: m.HomeTeam.Country, Strength: m.HomeTeam.Strength},
		AwayTeam: teamDTO{ID: m.AwayTeam.Id, Name: m.AwayTeam.Name, Country: m.AwayTeam.Country, Strength: m.AwayTeam.Strength},
		StartTime: m.StartTime.AsTime().Format("2006-01-02T15:04:05Z"),
		Status:    m.Status,
		WinnerTeamID: m.WinnerTeamId,
	}
}

func toOddsDTO(odds []*matchv1.Odd) []oddDTO {
	out := []oddDTO{}
	for _, o := range odds {
		out = append(out, oddDTO{
			ID: o.Id, MatchID: o.MatchId, MarketType: o.MarketType,
			Outcome: o.Outcome, OddValue: o.OddValue, Active: o.Active,
		})
	}
	return out
}
