package handlers

import (
	"net/http"
	"strconv"

	commonv1 "github.com/abuka13/adibet/gen/proto/common/v1"
	userv1 "github.com/abuka13/adibet/gen/proto/user/v1"
	"github.com/abuka13/adibet/internal/gateway/middleware"
	"github.com/abuka13/adibet/internal/shared/httputil"
)

type ProfileHandler struct {
	users userv1.UserServiceClient
}

func NewProfile(users userv1.UserServiceClient) *ProfileHandler {
	return &ProfileHandler{users: users}
}

type walletDTO struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Balance  string `json:"balance"`
	Currency string `json:"currency"`
}

type moneyRequest struct {
	Amount      string `json:"amount"`
	Description string `json:"description"`
}

type transactionDTO struct {
	ID          string `json:"id"`
	WalletID    string `json:"wallet_id"`
	Type        string `json:"type"`
	Amount      string `json:"amount"`
	Status      string `json:"status"`
	ReferenceID string `json:"reference_id"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}

func (h *ProfileHandler) Me(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UserID(r.Context())
	p, err := h.users.GetProfile(r.Context(), &userv1.GetProfileRequest{UserId: uid})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toProfile(p))
}

func (h *ProfileHandler) Wallet(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UserID(r.Context())
	wal, err := h.users.GetBalance(r.Context(), &userv1.GetBalanceRequest{UserId: uid})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, walletDTO{ID: wal.Id, UserID: wal.UserId, Balance: wal.Balance, Currency: wal.Currency})
}

func (h *ProfileHandler) Deposit(w http.ResponseWriter, r *http.Request) {
	h.moneyOp(w, r, true)
}

func (h *ProfileHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	h.moneyOp(w, r, false)
}

func (h *ProfileHandler) moneyOp(w http.ResponseWriter, r *http.Request, deposit bool) {
	uid := middleware.UserID(r.Context())
	var req moneyRequest
	if err := httputil.ReadJSON(r, &req); err != nil {
		httputil.WriteError(w, err)
		return
	}
	in := &userv1.MoneyOpRequest{UserId: uid, Amount: req.Amount, Description: req.Description}
	var resp *userv1.Wallet
	var err error
	if deposit {
		resp, err = h.users.Deposit(r.Context(), in)
	} else {
		resp, err = h.users.Withdraw(r.Context(), in)
	}
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, walletDTO{ID: resp.Id, UserID: resp.UserId, Balance: resp.Balance, Currency: resp.Currency})
}

func (h *ProfileHandler) Transactions(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UserID(r.Context())
	page := parseInt(r.URL.Query().Get("page"), 1)
	size := parseInt(r.URL.Query().Get("page_size"), 20)
	resp, err := h.users.GetTransactionHistory(r.Context(), &userv1.TxHistoryRequest{
		UserId: uid, Pagination: &commonv1.Pagination{Page: int32(page), PageSize: int32(size)},
	})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	items := []transactionDTO{}
	for _, t := range resp.Items {
		items = append(items, transactionDTO{
			ID: t.Id, WalletID: t.WalletId, Type: t.Type, Amount: t.Amount,
			Status: t.Status, ReferenceID: t.ReferenceId, Description: t.Description,
			CreatedAt: t.CreatedAt.AsTime().Format("2006-01-02T15:04:05Z"),
		})
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"page":  resp.PageInfo.Page,
		"page_size": resp.PageInfo.PageSize,
		"total": resp.PageInfo.Total,
	})
}

func parseInt(s string, fallback int) int {
	if s == "" {
		return fallback
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}
