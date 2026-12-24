package services

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/ratul0407/dilectus-go/internal/domain/entities"
	"github.com/ratul0407/dilectus-go/internal/domain/events/repositories"
)

var ErrRequestInFlight = errors.New("a request with this idempotency key is already in progress")

var ErrIdempotencyKeyReuse = errors.New("idempotency key was already used with a different request")

var reservationTTL = time.Minute

func WithIdempotency[T any](ctx context.Context, repo repositories.IdempotencyRepository, key string, cmd any, execute func() (*T, error)) (*T, error) {
	if key == "" {
		return execute()
	}
	requestJSON, err := json.Marshal(cmd)
	if err != nil {
		return nil, fmt.Errorf("marshal idempotency request: %w:", err)
	}
	record := entities.NewIdempotencyRecord(key, string(requestJSON))
	reserved := false
	for attempt := 0; attempt < 3 && !reserved; attempt++ {
		reserved, err = repo.Reserve(ctx, record)
		if err != nil {
			return nil, err
		}
		if reserved {
			break
		}
		existing, err := repo.FindByKey(ctx, key)
		if err != nil {
			return nil, err
		}

		if existing == nil {
			continue
		}
		if existing.Request != string(requestJSON) {
			return nil, ErrIdempotencyKeyReuse
		}

		if existing.IsCompleted() {
			var result T
			if err := json.Unmarshal([]byte(existing.Response), &result); err != nil {
				return nil, fmt.Errorf("unmarshal cached idempotency response: %w", err)
			}
			return &result, nil
		}
		if time.Since(existing.CreatedAt) < reservationTTL {
			return nil, ErrRequestInFlight
		}

		if err := repo.Delete(ctx, key); err != nil {
			return nil, err
		}
	}
	if !reserved {
		return nil, ErrRequestInFlight
	}
	result, err := execute()
	if err != nil {
		if deleteErr := repo.Delete(context.WithoutCancel(ctx), key); deleteErr != nil {
			slog.WarnContext(ctx, "failed to release idempotency key", slog.String("idempotency_key", key), slog.Any("error", deleteErr))
		}
		return nil, err
	}
	storeResponse(context.WithoutCancel(ctx), repo, key, result)
	return result, nil

}

func storeResponse(ctx context.Context, repo repositories.IdempotencyRepository, key string, result any) {
	responseJSON, err := json.Marshal(result)
	if err != nil {
		slog.WarnContext(ctx, "failed to marshal idempotency response", slog.String("idempotency_key", key), slog.Any("error", err))
		return
	}
	if err := repo.SetResponse(ctx, key, string(responseJSON), 200); err != nil {
		slog.WarnContext(ctx, "failed to persist idempotency response", slog.String("idempotency_key", key), slog.Any("error", err))
	}
}
