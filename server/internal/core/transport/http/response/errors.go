package response

import (
	"context"
	"errors"

	"server/internal/core/apperr"
	"server/internal/core/logger"

	"github.com/danielgtaylor/huma/v2"
)

func Error(ctx context.Context, err error, msg string) huma.StatusError {
	log := logger.FromContext(ctx)

	switch {
	case errors.Is(err, apperr.ErrInvalidArgument):
		log.DebugContext(ctx, msg, "err", err)
		return huma.Error400BadRequest(msg)
	case errors.Is(err, apperr.ErrUnauthorized):
		log.WarnContext(ctx, msg, "err", err)
		return huma.Error401Unauthorized(msg)
	case errors.Is(err, apperr.ErrNotFound):
		log.DebugContext(ctx, msg, "err", err)
		return huma.Error404NotFound(msg)
	case errors.Is(err, apperr.ErrConflict):
		log.WarnContext(ctx, msg, "err", err)
		return huma.Error409Conflict(msg)
	default:
		log.ErrorContext(ctx, msg, "err", err)
		return huma.Error500InternalServerError("unexpected error occurred")
	}
}

func WriteError(api huma.API, ctx huma.Context, err error, msg string) {
	statusErr := Error(ctx.Context(), err, msg)
	_ = huma.WriteErr(api, ctx, statusErr.GetStatus(), statusErr.Error())
}
