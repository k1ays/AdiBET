package handlers

import (
	"net/http"

	"github.com/abuka13/adibet/internal/shared/httputil"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func mapGRPCError(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return httputil.NewError(http.StatusInternalServerError, "internal", err.Error())
	}
	switch st.Code() {
	case codes.OK:
		return nil
	case codes.NotFound:
		return httputil.NewError(http.StatusNotFound, "not_found", st.Message())
	case codes.AlreadyExists:
		return httputil.NewError(http.StatusConflict, "conflict", st.Message())
	case codes.InvalidArgument:
		return httputil.NewError(http.StatusBadRequest, "bad_request", st.Message())
	case codes.Unauthenticated:
		return httputil.NewError(http.StatusUnauthorized, "unauthorized", st.Message())
	case codes.PermissionDenied:
		return httputil.NewError(http.StatusForbidden, "forbidden", st.Message())
	case codes.FailedPrecondition:
		return httputil.NewError(http.StatusUnprocessableEntity, "failed_precondition", st.Message())
	case codes.ResourceExhausted:
		return httputil.NewError(http.StatusTooManyRequests, "rate_limited", st.Message())
	default:
		return httputil.NewError(http.StatusInternalServerError, "internal", st.Message())
	}
}
