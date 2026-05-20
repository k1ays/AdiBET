package handlers

import (
	"net/http"

	betv1 "github.com/abuka13/adibet/gen/proto/bet/v1"
	commonv1 "github.com/abuka13/adibet/gen/proto/common/v1"
	"github.com/abuka13/adibet/internal/gateway/middleware"
	"github.com/abuka13/adibet/internal/shared/httputil"
	"github.com/go-chi/chi/v5"
)

type BetHandler struct {
	bets betv1.BetServiceClient
}

func NewBet(bets betv1.BetServiceClient) *BetHandler {
	return &BetHandler{bets: bets}
}

type betItemDTO struct {
	ID              string `json:"id"`
	MatchID         string `json:"match_id"`
	MarketType      string `json:"market_type"`
	SelectedOutcome string `json:"selected_outcome"`
	OddValue        string `json:"odd_value"`
	Result          string `json:"result"`
}

type betDTO struct {
	ID          string       `json:"id"`
	UserID      string       `json:"user_id"`
	TotalAmount string       `json:"total_amount"`
	TotalOdd    string       `json:"total_odd"`
	PossibleWin string       `json:"possible_win"`
	Status      string       `json:"status"`
	CreatedAt   string       `json:"created_at"`
	Items       []betItemDTO `json:"items"`
}

type placeBetRequest struct {
	Stake string `json:"stake"`
	Items []struct {
		MatchID string `json:"match_id"`
		OddID   string `json:"odd_id"`
	} `json:"items"`
}

func (h *BetHandler) Place(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UserID(r.Context())
	var req placeBetRequest
	if err := httputil.ReadJSON(r, &req); err != nil {
		httputil.WriteError(w, err)
		return
	}
	var items []*betv1.BetItemInput
	for _, it := range req.Items {
		items = append(items, &betv1.BetItemInput{MatchId: it.MatchID, OddId: it.OddID})
	}
	resp, err := h.bets.PlaceBet(r.Context(), &betv1.PlaceBetRequest{
		UserId: uid, Stake: req.Stake, Items: items,
	})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, toBetDTO(resp))
}

func (h *BetHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	uid := middleware.UserID(r.Context())
	resp, err := h.bets.GetBet(r.Context(), &betv1.GetBetRequest{BetId: id})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	if middleware.Role(r.Context()) != "admin" && resp.UserId != uid {
		httputil.WriteError(w, httputil.ErrForbidden)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toBetDTO(resp))
}

func (h *BetHandler) Mine(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UserID(r.Context())
	page := parseInt(r.URL.Query().Get("page"), 1)
	size := parseInt(r.URL.Query().Get("page_size"), 20)
	resp, err := h.bets.GetUserBets(r.Context(), &betv1.GetUserBetsRequest{
		UserId: uid, Status: r.URL.Query().Get("status"),
		Pagination: &commonv1.Pagination{Page: int32(page), PageSize: int32(size)},
	})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	items := []betDTO{}
	for _, b := range resp.Bets {
		items = append(items, toBetDTO(b))
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"items":     items,
		"page":      resp.PageInfo.Page,
		"page_size": resp.PageInfo.PageSize,
		"total":     resp.PageInfo.Total,
	})
}

func (h *BetHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	uid := middleware.UserID(r.Context())
	resp, err := h.bets.CancelBet(r.Context(), &betv1.CancelBetRequest{BetId: id, UserId: uid})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toBetDTO(resp))
}

func (h *BetHandler) Leaderboard(w http.ResponseWriter, r *http.Request) {
	limit := parseInt(r.URL.Query().Get("limit"), 10)
	resp, err := h.bets.Leaderboard(r.Context(), &betv1.LeaderboardRequest{Limit: int32(limit)})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp.Entries)
}

func toBetDTO(b *betv1.Bet) betDTO {
	out := betDTO{
		ID: b.Id, UserID: b.UserId, TotalAmount: b.TotalAmount,
		TotalOdd: b.TotalOdd, PossibleWin: b.PossibleWin, Status: b.Status,
		CreatedAt: b.CreatedAt.AsTime().Format("2006-01-02T15:04:05Z"),
	}
	for _, it := range b.Items {
		out.Items = append(out.Items, betItemDTO{
			ID: it.Id, MatchID: it.MatchId, MarketType: it.MarketType,
			SelectedOutcome: it.SelectedOutcome, OddValue: it.OddValue, Result: it.Result,
		})
	}
	return out
}
