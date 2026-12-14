package api

import (
	"errors"
	"log/slog"

	"github.com/proffn/PenaltyGo/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ToStatus(err error) error {
	switch {
	case errors.Is(err, models.ErrInvalidPlayer),
		errors.Is(err, models.ErrInvalidName),
		errors.Is(err, models.ErrInvalidDirection),
		errors.Is(err, models.ErrInvalidShot),
		errors.Is(err, models.ErrInvalidID):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, models.ErrPlayerNotFound),
		errors.Is(err, models.ErrGameNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, models.ErrGameConflict):
		return status.Error(codes.Aborted, err.Error())
	}

	switch status.Code(err) {
	case codes.NotFound, codes.InvalidArgument:
		return err

	case codes.Unavailable:
		return status.Error(codes.Unavailable, "сервис временно недоступен")
	}

	slog.Error("internal error", "error", err)

	return status.Error(codes.Internal, "внутренняя ошибка сервера")
}
