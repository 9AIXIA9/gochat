package decider

import (
	"context"
	"gochat/internal/notification/domain"
	"gochat/internal/shared/contract"
	"gochat/internal/shared/kernel"
)

var _ domain.DeliveryDecider = (*OnlineAwareDecider)(nil)

// OnlineAwareDecider filters delivery channels based on user online status.
// - gateway channel: only included if the user has an active WebSocket connection
// - email channel: always included (async delivery, no online requirement)
type OnlineAwareDecider struct {
	checker domain.UserOnlineChecker
}

func NewOnlineAwareDecider(checker domain.UserOnlineChecker) *OnlineAwareDecider {
	return &OnlineAwareDecider{checker: checker}
}

func (d *OnlineAwareDecider) Decide(ctx context.Context, recipient kernel.UserID, suggested []contract.NotificationChannel) []contract.NotificationChannel {
	if len(suggested) == 0 {
		return nil
	}

	userOnline := d.checker.IsOnline(ctx, recipient)

	decided := make([]contract.NotificationChannel, 0, len(suggested))
	for _, ch := range suggested {
		switch ch {
		case contract.GatewayNotificationChannel:
			if userOnline {
				decided = append(decided, ch)
			}
			// skip gateway if user offline — no one to receive the push
		case contract.EmailNotificationChannel:
			// email is async; deliver regardless of online status
			decided = append(decided, ch)
		default:
			// unknown channel — pass through
			decided = append(decided, ch)
		}
	}
	return decided
}
