package grpcdelivery

import (
	"context"
	"errors"

	commonv1 "github.com/abuka13/adibet/gen/proto/common/v1"
	userv1 "github.com/abuka13/adibet/gen/proto/user/v1"
	"github.com/abuka13/adibet/internal/usersvc/domain"
	"github.com/abuka13/adibet/internal/usersvc/usecase"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	userv1.UnimplementedUserServiceServer
	uc *usecase.UseCase
}

func New(uc *usecase.UseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) Register(ctx context.Context, req *userv1.RegisterRequest) (*userv1.AuthResponse, error) {
	res, err := h.uc.Register(ctx, req.Username, req.Email, req.Password)
	if err != nil {
		return nil, mapError(err)
	}
	return authResponse(res), nil
}

func (h *Handler) Login(ctx context.Context, req *userv1.LoginRequest) (*userv1.AuthResponse, error) {
	res, err := h.uc.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, mapError(err)
	}
	return authResponse(res), nil
}

func (h *Handler) RefreshToken(ctx context.Context, req *userv1.RefreshTokenRequest) (*userv1.AuthResponse, error) {
	res, err := h.uc.Refresh(ctx, req.RefreshToken)
	if err != nil {
		return nil, mapError(err)
	}
	return authResponse(res), nil
}

func (h *Handler) ValidateToken(ctx context.Context, req *userv1.ValidateTokenRequest) (*userv1.ValidateTokenResponse, error) {
	userID, role, err := h.uc.ValidateToken(ctx, req.AccessToken)
	if err != nil {
		return &userv1.ValidateTokenResponse{Valid: false}, nil
	}
	return &userv1.ValidateTokenResponse{UserId: userID, Role: role, Valid: true}, nil
}

func (h *Handler) GetProfile(ctx context.Context, req *userv1.GetProfileRequest) (*userv1.Profile, error) {
	user, err := h.uc.GetProfile(ctx, req.UserId)
	if err != nil {
		return nil, mapError(err)
	}
	return toProfile(user), nil
}

func (h *Handler) GetBalance(ctx context.Context, req *userv1.GetBalanceRequest) (*userv1.Wallet, error) {
	w, err := h.uc.GetBalance(ctx, req.UserId)
	if err != nil {
		return nil, mapError(err)
	}
	return toWallet(w), nil
}

func (h *Handler) Deposit(ctx context.Context, req *userv1.MoneyOpRequest) (*userv1.Wallet, error) {
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid amount")
	}
	w, _, err := h.uc.Deposit(ctx, req.UserId, amount, req.ReferenceId, req.Description)
	if err != nil {
		return nil, mapError(err)
	}
	return toWallet(w), nil
}

func (h *Handler) Withdraw(ctx context.Context, req *userv1.MoneyOpRequest) (*userv1.Wallet, error) {
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid amount")
	}
	w, _, err := h.uc.Withdraw(ctx, req.UserId, amount, req.ReferenceId, req.Description, false)
	if err != nil {
		return nil, mapError(err)
	}
	return toWallet(w), nil
}

func (h *Handler) Credit(ctx context.Context, req *userv1.MoneyOpRequest) (*userv1.Wallet, error) {
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid amount")
	}
	w, _, err := h.uc.CreditPayout(ctx, req.UserId, amount, req.ReferenceId, req.Description)
	if err != nil {
		return nil, mapError(err)
	}
	return toWallet(w), nil
}

func (h *Handler) GetTransactionHistory(ctx context.Context, req *userv1.TxHistoryRequest) (*userv1.TxHistoryResponse, error) {
	page := int32(1)
	size := int32(20)
	if req.Pagination != nil {
		if req.Pagination.Page > 0 {
			page = req.Pagination.Page
		}
		if req.Pagination.PageSize > 0 {
			size = req.Pagination.PageSize
		}
	}
	items, total, err := h.uc.ListTransactions(ctx, req.UserId, page, size)
	if err != nil {
		return nil, mapError(err)
	}
	resp := &userv1.TxHistoryResponse{
		PageInfo: &commonv1.PageInfo{Page: page, PageSize: size, Total: total},
	}
	for _, it := range items {
		resp.Items = append(resp.Items, &userv1.Transaction{
			Id:          it.ID,
			WalletId:    it.WalletID,
			Type:        it.Type,
			Amount:      it.Amount.String(),
			Status:      it.Status,
			ReferenceId: it.ReferenceID,
			Description: it.Description,
			CreatedAt:   timestamppb.New(it.CreatedAt),
		})
	}
	return resp, nil
}

func toProfile(u *domain.User) *userv1.Profile {
	return &userv1.Profile{
		Id:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		Role:      u.Role,
		CreatedAt: timestamppb.New(u.CreatedAt),
	}
}

func toWallet(w *domain.Wallet) *userv1.Wallet {
	return &userv1.Wallet{
		Id:       w.ID,
		UserId:   w.UserID,
		Balance:  w.Balance.String(),
		Currency: w.Currency,
	}
}

func authResponse(r *usecase.AuthResult) *userv1.AuthResponse {
	return &userv1.AuthResponse{
		AccessToken:  r.AccessToken,
		RefreshToken: r.RefreshToken,
		Profile:      toProfile(r.User),
	}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrUserNotFound), errors.Is(err, domain.ErrWalletNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, domain.ErrEmailTaken), errors.Is(err, domain.ErrUsernameTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, domain.ErrInsufficientFunds):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domain.ErrInvalidAmount):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
