package grpcdelivery

import (
	"context"

	commonv1 "github.com/abuka13/adibet/gen/proto/common/v1"
	notificationv1 "github.com/abuka13/adibet/gen/proto/notification/v1"
	"github.com/abuka13/adibet/internal/notificationsvc/domain"
	"github.com/abuka13/adibet/internal/notificationsvc/usecase"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	notificationv1.UnimplementedNotificationServiceServer
	uc *usecase.UseCase
}

func New(uc *usecase.UseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) ListUserNotifications(ctx context.Context, req *notificationv1.ListUserNotificationsRequest) (*notificationv1.ListUserNotificationsResponse, error) {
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
	items, total, err := h.uc.ListByUser(ctx, req.UserId, page, size)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	resp := &notificationv1.ListUserNotificationsResponse{
		PageInfo: &commonv1.PageInfo{Page: page, PageSize: size, Total: total},
	}
	for _, it := range items {
		resp.Items = append(resp.Items, toNotification(&it))
	}
	return resp, nil
}

func toNotification(n *domain.Notification) *notificationv1.Notification {
	return &notificationv1.Notification{
		Id:        n.ID,
		UserId:    n.UserID,
		Email:     n.Email,
		Type:      n.Type,
		Status:    n.Status,
		Subject:   n.Subject,
		Message:   n.Message,
		CreatedAt: timestamppb.New(n.CreatedAt),
	}
}
