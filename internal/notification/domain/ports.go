//go:generate mockgen -source=ports.go -destination=./mocks/mock_ports.go -package=mocks
package domain

import (
	"context"
	"encoding/json"
	"gochat/internal/shared/contract"
	"gochat/internal/shared/kernel"
)

type IntentIDGenerator interface {
	Generate() NotificationIntentID
}

// UserOnlineChecker checks whether a user currently has active WebSocket connections.
type UserOnlineChecker interface {
	IsOnline(ctx context.Context, userID kernel.UserID) bool
}

// DeliveryDecider decides which channels should be used for delivery
// based on the producer's suggestion, the recipient, and current context (user online status, preferences, etc.).
type DeliveryDecider interface {
	// Decide maps the producer's suggested channels to the actual channels to use for the given recipient.
	Decide(ctx context.Context, recipient kernel.UserID, suggested []contract.NotificationChannel) []contract.NotificationChannel
}

// DeliveryService delivers a notification payload through a specific channel.
type DeliveryService interface {
	Deliver(ctx context.Context, recipient kernel.UserID, channel contract.NotificationChannel, rawPayload json.RawMessage) error
}
