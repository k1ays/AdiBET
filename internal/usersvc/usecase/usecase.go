package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/abuka13/adibet/internal/shared/events"
	"github.com/abuka13/adibet/internal/shared/jwtutil"
	"github.com/abuka13/adibet/internal/shared/natsbus"
	"github.com/abuka13/adibet/internal/usersvc/domain"
	"github.com/abuka13/adibet/internal/usersvc/repository"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
)

type UseCase struct {
	repo  *repository.Repository
	jwt   *jwtutil.Manager
	bus   *natsbus.Bus
	cache *redis.Client
}

func New(repo *repository.Repository, jwt *jwtutil.Manager, bus *natsbus.Bus, cache *redis.Client) *UseCase {
	return &UseCase{repo: repo, jwt: jwt, bus: bus, cache: cache}
}

type AuthResult struct {
	AccessToken  string
	RefreshToken string
	User         *domain.User
}

func (u *UseCase) Register(ctx context.Context, username, email, password string) (*AuthResult, error) {
	username = strings.TrimSpace(username)
	email = strings.ToLower(strings.TrimSpace(email))
	if username == "" || email == "" || len(password) < 6 {
		return nil, errors.New("invalid input")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &domain.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		Role:         domain.RoleUser,
	}
	wallet := &domain.Wallet{Currency: "USD", Balance: decimal.NewFromInt(0)}
	if err := u.repo.CreateUserAndWallet(ctx, user, wallet); err != nil {
		return nil, err
	}

	if u.bus != nil {
		_ = u.bus.Publish(events.SubjectUserRegistered, events.UserRegistered{
			UserID:    user.ID,
			Email:     user.Email,
			Username:  user.Username,
			CreatedAt: user.CreatedAt,
		})
	}
	return u.issueTokens(ctx, user)
}

func (u *UseCase) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := u.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	return u.issueTokens(ctx, user)
}

func (u *UseCase) Refresh(ctx context.Context, refreshToken string) (*AuthResult, error) {
	claims, err := u.jwt.ValidateRefresh(refreshToken)
	if err != nil {
		return nil, err
	}
	stored, err := u.repo.FindRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}
	if stored.UserID != claims.UserID || stored.ExpiresAt.Before(time.Now()) {
		_ = u.repo.DeleteRefreshToken(ctx, refreshToken)
		return nil, errors.New("refresh token expired")
	}
	_ = u.repo.DeleteRefreshToken(ctx, refreshToken)
	user, err := u.repo.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}
	return u.issueTokens(ctx, user)
}

func (u *UseCase) issueTokens(ctx context.Context, user *domain.User) (*AuthResult, error) {
	access, _, err := u.jwt.IssueAccess(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	refresh, exp, err := u.jwt.IssueRefresh(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	if err := u.repo.SaveRefreshToken(ctx, &domain.RefreshToken{
		UserID:    user.ID,
		Token:     refresh,
		ExpiresAt: exp,
	}); err != nil {
		return nil, err
	}
	u.cacheUser(ctx, user)
	return &AuthResult{AccessToken: access, RefreshToken: refresh, User: user}, nil
}

func (u *UseCase) cacheUser(ctx context.Context, user *domain.User) {
	if u.cache == nil {
		return
	}
	data, err := json.Marshal(user)
	if err != nil {
		return
	}
	_ = u.cache.Set(ctx, "user:profile:"+user.ID, data, 10*time.Minute).Err()
}

func (u *UseCase) GetProfile(ctx context.Context, userID string) (*domain.User, error) {
	if u.cache != nil {
		if data, err := u.cache.Get(ctx, "user:profile:"+userID).Bytes(); err == nil {
			var cached domain.User
			if err := json.Unmarshal(data, &cached); err == nil {
				return &cached, nil
			}
		}
	}
	user, err := u.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	u.cacheUser(ctx, user)
	return user, nil
}

func (u *UseCase) GetBalance(ctx context.Context, userID string) (*domain.Wallet, error) {
	return u.repo.GetWalletByUser(ctx, userID)
}

func (u *UseCase) Deposit(ctx context.Context, userID string, amount decimal.Decimal, ref, desc string) (*domain.Wallet, *domain.Transaction, error) {
	return u.repo.ApplyMoneyOp(ctx, repository.MoneyOp{
		UserID: userID, Amount: amount, Type: domain.TxTypeDeposit,
		ReferenceID: ref, Description: desc,
	})
}

func (u *UseCase) Withdraw(ctx context.Context, userID string, amount decimal.Decimal, ref, desc string, bet bool) (*domain.Wallet, *domain.Transaction, error) {
	t := domain.TxTypeWithdraw
	if bet {
		t = domain.TxTypeBetStake
	}
	return u.repo.ApplyMoneyOp(ctx, repository.MoneyOp{
		UserID: userID, Amount: amount, Type: t,
		ReferenceID: ref, Description: desc,
	})
}

func (u *UseCase) CreditPayout(ctx context.Context, userID string, amount decimal.Decimal, ref, desc string) (*domain.Wallet, *domain.Transaction, error) {
	return u.repo.ApplyMoneyOp(ctx, repository.MoneyOp{
		UserID: userID, Amount: amount, Type: domain.TxTypeBetPayout,
		ReferenceID: ref, Description: desc, AllowNegative: false,
	})
}

func (u *UseCase) ListTransactions(ctx context.Context, userID string, page, pageSize int32) ([]domain.Transaction, int64, error) {
	return u.repo.ListTransactions(ctx, userID, page, pageSize)
}

func (u *UseCase) ValidateToken(ctx context.Context, token string) (string, string, error) {
	claims, err := u.jwt.ValidateAccess(token)
	if err != nil {
		return "", "", err
	}
	return claims.UserID, claims.Role, nil
}
