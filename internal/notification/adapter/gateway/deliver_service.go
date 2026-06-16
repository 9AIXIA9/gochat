package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"gochat/internal/gateway/core"
	"gochat/internal/notification/domain"
	"gochat/internal/shared/contract"
	"gochat/internal/shared/kernel"
)

var _ domain.DeliveryService = (*DeliverService)(nil)

type DeliverService struct {
	gateway contract.GatewayService
}

func NewDeliverService(gateway contract.GatewayService) *DeliverService {
	return &DeliverService{gateway: gateway}
}

func (s *DeliverService) Deliver(ctx context.Context, recipient kernel.UserID, channel contract.NotificationChannel, rawPayload json.RawMessage) error {
	switch channel {
	case contract.GatewayNotificationChannel:
		return s.gateway.PushToUser(ctx, recipient, core.NewEnvelop(domain.ActionPushNotification, rawPayload))
	case contract.EmailNotificationChannel:
		// TODO: implement email delivery when email service is available
		return fmt.Errorf("email delivery not implemented")
	default:
		return fmt.Errorf("unknown notification channel %q", channel)
	}
}
