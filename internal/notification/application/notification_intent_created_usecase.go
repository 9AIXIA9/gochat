package application

import (
	"context"
	"encoding/json"
	"fmt"
	"gochat/internal/notification/domain"
	"gochat/internal/shared/contract"
	myErrors "gochat/internal/shared/errors"
	"gochat/internal/shared/kernel"
	"gochat/pkg/validate"
	"go.uber.org/zap"
)

type NotificationIntentCreatedUseCase kernel.UseCase[*NotificationIntentCreatedInput, *kernel.NoOutput]

type NotificationIntentCreatedInput struct {
	ID          kernel.MessageID
	RecipientID kernel.UserID
	Channels    []contract.NotificationChannel // producer's suggestion
	RawPayload  json.RawMessage
}

func (r *NotificationIntentCreatedInput) Validate() error {
	if len(r.ID) == 0 {
		return myErrors.WrapBusiness(myErrors.ErrEmptyInput, "notification id can't be empty")
	}
	if len(r.RecipientID) == 0 {
		return myErrors.WrapBusiness(myErrors.ErrEmptyInput, "recipient id can't be empty")
	}
	if len(r.RawPayload) == 0 {
		return myErrors.WrapBusiness(myErrors.ErrEmptyInput, "raw payload can't be empty")
	}
	if len(r.Channels) == 0 {
		return myErrors.WrapBusiness(myErrors.ErrEmptyInput, "channels can't be empty")
	}
	for _, channel := range r.Channels {
		if !channel.IsValid() {
			return myErrors.WrapBusiness(myErrors.ErrInvalidFormat, "invalid notification channel")
		}
	}
	return nil
}

type notificationIntentCreatedUseCase struct {
	decider  domain.DeliveryDecider
	delivery domain.DeliveryService
}

func NewNotificationIntentCreatedUseCase(
	decider domain.DeliveryDecider,
	delivery domain.DeliveryService,
) (NotificationIntentCreatedUseCase, error) {
	if err := validate.NotNil(
		decider,
		delivery,
	); err != nil {
		return nil, err
	}

	return &notificationIntentCreatedUseCase{
		decider:  decider,
		delivery: delivery,
	}, nil
}

func (uc *notificationIntentCreatedUseCase) Execute(ctx context.Context, input *NotificationIntentCreatedInput) (*kernel.NoOutput, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Notification decides which channels to actually use — the producer only suggested.
	decidedChannels := uc.decider.Decide(ctx, input.RecipientID, input.Channels)
	if len(decidedChannels) == 0 {
		return &kernel.NoOutput{}, fmt.Errorf("notification %s: delivery decider returned no channels", input.ID)
	}

	intent := domain.NewNotificationIntent(
		domain.NotificationIntentID(input.ID),
		input.Channels,    // suggested
		decidedChannels,   // decided
		input.RawPayload,
	)

	var lastErr error
	for _, channel := range decidedChannels {
		err := uc.delivery.Deliver(ctx, input.RecipientID, channel, input.RawPayload)
		if err != nil {
			_ = intent.MarkFailed(channel, err)
			zap.L().Error("notification delivery failed",
				zap.String("notification_id", string(input.ID)),
				zap.String("recipient_id", string(input.RecipientID)),
				zap.String("channel", string(channel)),
				zap.Error(err),
			)
			lastErr = err
			continue
		}
		_ = intent.MarkDelivered(channel)
		zap.L().Info("notification delivered",
			zap.String("notification_id", string(input.ID)),
			zap.String("recipient_id", string(input.RecipientID)),
			zap.String("channel", string(channel)),
		)
	}

	if lastErr != nil {
		return &kernel.NoOutput{}, fmt.Errorf("notification %s: delivery failed for one or more channels: %w", input.ID, lastErr)
	}

	return &kernel.NoOutput{}, nil
}
