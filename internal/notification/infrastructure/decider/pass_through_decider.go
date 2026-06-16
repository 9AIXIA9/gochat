package decider

import (
	"context"
	"gochat/internal/notification/domain"
	"gochat/internal/shared/contract"
)

var _ domain.DeliveryDecider = (*PassThroughDecider)(nil)

// PassThroughDecider uses the producer's suggested channels as-is.
// This is the default strategy — replace with smarter logic later
// (check user online status, preferences, channel availability, etc.).
type PassThroughDecider struct{}

func NewPassThroughDecider() *PassThroughDecider {
	return &PassThroughDecider{}
}

func (d *PassThroughDecider) Decide(_ context.Context, suggested []contract.NotificationChannel) []contract.NotificationChannel {
	if len(suggested) == 0 {
		return nil
	}
	result := make([]contract.NotificationChannel, len(suggested))
	copy(result, suggested)
	return result
}
