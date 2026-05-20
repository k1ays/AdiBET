package handlers

import (
	"net/http"

	commonv1 "github.com/abuka13/adibet/gen/proto/common/v1"
	notificationv1 "github.com/abuka13/adibet/gen/proto/notification/v1"
	"github.com/abuka13/adibet/internal/gateway/middleware"
	"github.com/abuka13/adibet/internal/shared/httputil"
)

type NotificationHandler struct {
	notifications notificationv1.NotificationServiceClient
}

func NewNotification(n notificationv1.NotificationServiceClient) *NotificationHandler {
	return &NotificationHandler{notifications: n}
}

func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UserID(r.Context())
	page := parseInt(r.URL.Query().Get("page"), 1)
	size := parseInt(r.URL.Query().Get("page_size"), 20)
	resp, err := h.notifications.ListUserNotifications(r.Context(), &notificationv1.ListUserNotificationsRequest{
		UserId: uid, Pagination: &commonv1.Pagination{Page: int32(page), PageSize: int32(size)},
	})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	type dto struct {
		ID        string `json:"id"`
		Type      string `json:"type"`
		Status    string `json:"status"`
		Subject   string `json:"subject"`
		Message   string `json:"message"`
		CreatedAt string `json:"created_at"`
	}
	items := []dto{}
	for _, n := range resp.Items {
		items = append(items, dto{
			ID: n.Id, Type: n.Type, Status: n.Status,
			Subject: n.Subject, Message: n.Message,
			CreatedAt: n.CreatedAt.AsTime().Format("2006-01-02T15:04:05Z"),
		})
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"items":     items,
		"page":      resp.PageInfo.Page,
		"page_size": resp.PageInfo.PageSize,
		"total":     resp.PageInfo.Total,
	})
}
