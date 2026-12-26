package outbox

import (
	"context"
	"log/slog"
	"time"

	db "github.com/ratul0407/dilectus-go/internal/infrastructure/db/sqlc"
)

type Publisher interface {
	Publish(ctx context.Context, eventName string, payload []byte) error
}

type SlogPublisher struct{}

func (SlogPublisher) Publish(ctx context.Context, eventName string, payload []byte) error {
	slog.InfoContext(ctx, "publishing domain event", slog.String("event", eventName), slog.String("payload", string(payload)))
	return nil
}

type Relay struct {
	queries   *db.Queries
	publisher Publisher
	interval  time.Duration
	batchSize int32
}

func NewRelay(queries *db.Queries, publisher Publisher, interval time.Duration) *Relay {
	return &Relay{
		queries:   queries,
		publisher: publisher,
		interval:  interval,
		batchSize: 100,
	}
}

func (r *Relay) Start(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.relayBatch(ctx); err != nil {
				slog.ErrorContext(ctx, "outbox relay batch failed", slog.Any("error", err))
			}
		}
	}
}

func (r *Relay) relayBatch(ctx context.Context) error {
	events, err := r.queries.GetUnpublishedOutboxEvents(ctx, r.batchSize)
	if err != nil {
		return err
	}
	for _, event := range events {
		if err := r.publisher.Publish(ctx, event.EventName, event.Payload); err != nil {
			return err
		}
		if err := r.queries.MarkOutboxEventPublished(ctx, event.ID); err != nil {
			return err
		}
	}
	return nil
}
