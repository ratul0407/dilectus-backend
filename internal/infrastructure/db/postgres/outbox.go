package postgres

import (
	"context"
	"encoding/json/v2"

	"github.com/ratul0407/dilectus-go/internal/domain/events"
	db "github.com/ratul0407/dilectus-go/internal/infrastructure/db/sqlc"
)

func insertOutboxEvents(ctx context.Context, queries *db.Queries, domainEvents []events.DomainEvent) error {
	for _, event := range domainEvents {
		payload, err := json.Marshal(event)
		if err != nil {
			return err
		}

		if err := queries.InsertOutboxEvent(ctx, db.InsertOutboxEventParams{
			ID:          event.EventId(),
			AggregateID: event.AggregateId(),
			EventName:   event.EventName(),
			Payload:     payload,
			OccurredAt:  event.OccurredAt(),
		}); err != nil {
			return err
		}
	}
	return nil
}
