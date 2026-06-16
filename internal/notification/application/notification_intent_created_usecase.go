package application

import (
	"context"
	"encoding/json"
	"fmt"
	"gochat/internal/infrastructure/metrics"
	"gochat/internal/notification/domain"
	"gochat/internal/shared/contract"
	myErrors "gochat/internal/shared/errors"
	"gochat/internal/shared/kernel"
	"gochat/pkg/retry"
	"gochat/pkg/validate"
	"time"

	"go.uber.org/zap"
)

const (
	defaultMaxRetries  = 3
	defaultBaseDelay   = 100 * time.Millisecond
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
	decider    domain.DeliveryDecider
	delivery   domain.DeliveryService
	maxRetries int
	baseDelay  time.Duration
}

type NotificationIntentCreatedUseCaseOption func(*notificationIntentCreatedUseCase)

func WithRetryConfig(maxRetries int, baseDelay time.Duration) NotificationIntentCreatedUseCaseOption {
	return func(uc *notificationIntentCreatedUseCase) {
		if maxRetries > 0 {
			uc.maxRetries = maxRetries
		}
		if baseDelay > 0 {
			uc.baseDelay = baseDelay
		}
	}
}

func NewNotificationIntentCreatedUseCase(
	decider domain.DeliveryDecider,
	delivery domain.DeliveryService,
	opts ...NotificationIntentCreatedUseCaseOption,
) (NotificationIntentCreatedUseCase, error) {
	if err := validate.NotNil(
		decider,
		delivery,
	); err != nil {
		return nil, err
	}

	uc := &notificationIntentCreatedUseCase{
		decider:    decider,
		delivery:   delivery,
		maxRetries: defaultMaxRetries,
		baseDelay:  defaultBaseDelay,
	}

	for _, opt := range opts {
		opt(uc)
	}

	return uc, nil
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
		err := uc.deliverWithRetry(ctx, input, intent, channel)
		if err != nil {
			lastErr = err
		}
	}

	if lastErr != nil {
		return &kernel.NoOutput{}, fmt.Errorf("notification %s: delivery failed for one or more channels: %w", input.ID, lastErr)
	}

	return &kernel.NoOutput{}, nil
}

func (uc *notificationIntentCreatedUseCase) deliverWithRetry(
	ctx context.Context,
	input *NotificationIntentCreatedInput,
	intent *domain.NotificationIntent,
	channel contract.NotificationChannel,
) error {
	start := time.Now()

	for attempt := 0; attempt <= uc.maxRetries; attempt++ {
		err := uc.delivery.Deliver(ctx, input.RecipientID, channel, input.RawPayload)
		if err == nil {
			_ = intent.MarkDelivered(channel)
			zap.L().Info("notification delivered",
				zap.String("notification_id", string(input.ID)),
				zap.String("recipient_id", string(input.RecipientID)),
				zap.String("channel", string(channel)),
				zap.Int("attempt", attempt),
			)
			metrics.NotifDeliver(ctx, string(channel), "succeeded")
			metrics.NotifDeliverDelay(ctx, string(channel), "succeeded", time.Since(start).Seconds())
			return nil
		}

		_ = intent.MarkFailed(channel, err)
		if attempt < uc.maxRetries {
			zap.L().Warn("notification delivery failed, retrying",
				zap.String("notification_id", string(input.ID)),
				zap.String("recipient_id", string(input.RecipientID)),
				zap.String("channel", string(channel)),
				zap.Int("attempt", attempt),
				zap.Int("max_retries", uc.maxRetries),
				zap.Error(err),
			)
			retry.Wait(ctx, attempt, uc.baseDelay)
			continue
		}

		zap.L().Error("notification delivery failed after all retries",
			zap.String("notification_id", string(input.ID)),
			zap.String("recipient_id", string(input.RecipientID)),
			zap.String("channel", string(channel)),
			zap.Int("attempts", attempt+1),
			zap.Error(err),
		)
		metrics.NotifDeliver(ctx, string(channel), "failed")
		metrics.NotifDeliverDelay(ctx, string(channel), "failed", time.Since(start).Seconds())
	}

	delivery, _ := intent.Delivery(channel)
	return fmt.Errorf("channel %q: delivery failed after %d attempts: %w", channel, delivery.Retries(), delivery.Err())
}
