package application_test

import (
	"context"
	"encoding/json"
	"gochat/internal/notification/application"
	"gochat/internal/shared/contract"
	myErrors "gochat/internal/shared/errors"
	"gochat/internal/shared/kernel"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	fixedMessageID   kernel.MessageID = "notification-123"
	fixedRecipientID kernel.UserID    = "user-456"
	fixedSenderID    kernel.UserID    = "user-789"
	fixedContent     string           = "Hello, this is a notification!"
)

type AliasPayload struct {
	Content  string
	SenderID kernel.UserID
	SendAt   time.Time
}

// mockDecider implements domain.DeliveryDecider with testify/mock.
type mockDecider struct {
	mock.Mock
}

func (m *mockDecider) Decide(ctx context.Context, recipient kernel.UserID, suggested []contract.NotificationChannel) []contract.NotificationChannel {
	args := m.Called(ctx, recipient, suggested)
	return args.Get(0).([]contract.NotificationChannel)
}

// mockDeliveryService implements domain.DeliveryService with testify/mock.
type mockDeliveryService struct {
	mock.Mock
}

func (m *mockDeliveryService) Deliver(ctx context.Context, recipient kernel.UserID, channel contract.NotificationChannel, rawPayload json.RawMessage) error {
	args := m.Called(ctx, recipient, channel, rawPayload)
	return args.Error(0)
}

// noRetry disables retry for tests that don't need it.
func noRetry() application.NotificationIntentCreatedUseCaseOption {
	return application.WithRetryConfig(0, 0)
}

func TestNotificationIntentCreatedInput_Validate(t *testing.T) {
	fixedRawPayload, err := json.Marshal(&AliasPayload{
		Content:  fixedContent,
		SenderID: fixedSenderID,
		SendAt:   time.Now().UTC(),
	})
	require.NoError(t, err)

	singleChannel := []contract.NotificationChannel{contract.GatewayNotificationChannel}

	t.Run("valid input", func(t *testing.T) {
		input := &application.NotificationIntentCreatedInput{
			ID:          fixedMessageID,
			RecipientID: fixedRecipientID,
			Channels:    singleChannel,
			RawPayload:  fixedRawPayload,
		}
		err = input.Validate()
		assert.NoError(t, err)
	})

	t.Run("empty notification id", func(t *testing.T) {
		input := &application.NotificationIntentCreatedInput{ID: ""}
		err = input.Validate()
		assert.ErrorIs(t, err, myErrors.ErrEmptyInput)
	})

	t.Run("empty recipient id", func(t *testing.T) {
		input := &application.NotificationIntentCreatedInput{
			ID: fixedMessageID, RecipientID: "",
		}
		err = input.Validate()
		assert.ErrorIs(t, err, myErrors.ErrEmptyInput)
	})

	t.Run("empty channels", func(t *testing.T) {
		input := &application.NotificationIntentCreatedInput{
			ID: fixedMessageID, RecipientID: fixedRecipientID,
			Channels: []contract.NotificationChannel{}, RawPayload: fixedRawPayload,
		}
		err = input.Validate()
		assert.ErrorIs(t, err, myErrors.ErrEmptyInput)
	})

	t.Run("invalid channel", func(t *testing.T) {
		input := &application.NotificationIntentCreatedInput{
			ID: fixedMessageID, RecipientID: fixedRecipientID,
			Channels: []contract.NotificationChannel{"sms"}, RawPayload: fixedRawPayload,
		}
		err = input.Validate()
		assert.ErrorIs(t, err, myErrors.ErrInvalidFormat)
	})

	t.Run("empty raw payload", func(t *testing.T) {
		input := &application.NotificationIntentCreatedInput{
			ID: fixedMessageID, RecipientID: fixedRecipientID,
			Channels: singleChannel, RawPayload: nil,
		}
		err = input.Validate()
		assert.ErrorIs(t, err, myErrors.ErrEmptyInput)
	})
}

func TestNewNotificationIntentCreatedUseCase(t *testing.T) {
	t.Run("creates use case with valid dependencies", func(t *testing.T) {
		uc, err := application.NewNotificationIntentCreatedUseCase(
			new(mockDecider), new(mockDeliveryService),
		)
		require.NoError(t, err)
		require.NotNil(t, uc)
	})

	t.Run("rejects nil decider", func(t *testing.T) {
		uc, err := application.NewNotificationIntentCreatedUseCase(
			nil, new(mockDeliveryService),
		)
		require.ErrorIs(t, err, myErrors.ErrEmptyPointer)
		require.Nil(t, uc)
	})

	t.Run("rejects nil delivery service", func(t *testing.T) {
		uc, err := application.NewNotificationIntentCreatedUseCase(
			new(mockDecider), nil,
		)
		require.ErrorIs(t, err, myErrors.ErrEmptyPointer)
		require.Nil(t, uc)
	})
}

func TestExecute_SingleChannel_Succeeds(t *testing.T) {
	fixedRawPayload, _ := json.Marshal(&AliasPayload{
		Content: fixedContent, SenderID: fixedSenderID, SendAt: time.Now().UTC(),
	})
	suggested := []contract.NotificationChannel{contract.GatewayNotificationChannel}

	decider := new(mockDecider)
	decider.On("Decide", mock.Anything, fixedRecipientID, suggested).Return(suggested)
	delivery := new(mockDeliveryService)
	delivery.On("Deliver", mock.Anything, fixedRecipientID, contract.GatewayNotificationChannel, mock.Anything).Return(nil)

	uc, _ := application.NewNotificationIntentCreatedUseCase(decider, delivery, noRetry())
	_, err := uc.Execute(context.Background(), &application.NotificationIntentCreatedInput{
		ID: fixedMessageID, RecipientID: fixedRecipientID,
		Channels: suggested, RawPayload: fixedRawPayload,
	})
	assert.NoError(t, err)
	decider.AssertExpectations(t)
	delivery.AssertExpectations(t)
}

func TestExecute_MultiChannel_AllSucceed(t *testing.T) {
	fixedRawPayload, _ := json.Marshal(&AliasPayload{
		Content: fixedContent, SenderID: fixedSenderID, SendAt: time.Now().UTC(),
	})
	suggested := []contract.NotificationChannel{contract.GatewayNotificationChannel, contract.EmailNotificationChannel}

	decider := new(mockDecider)
	decider.On("Decide", mock.Anything, fixedRecipientID, suggested).Return(suggested)
	delivery := new(mockDeliveryService)
	delivery.On("Deliver", mock.Anything, fixedRecipientID, contract.GatewayNotificationChannel, mock.Anything).Return(nil)
	delivery.On("Deliver", mock.Anything, fixedRecipientID, contract.EmailNotificationChannel, mock.Anything).Return(nil)

	uc, _ := application.NewNotificationIntentCreatedUseCase(decider, delivery, noRetry())
	_, err := uc.Execute(context.Background(), &application.NotificationIntentCreatedInput{
		ID: fixedMessageID, RecipientID: fixedRecipientID,
		Channels: suggested, RawPayload: fixedRawPayload,
	})
	assert.NoError(t, err)
	decider.AssertExpectations(t)
	delivery.AssertExpectations(t)
}

func TestExecute_PartialFailure(t *testing.T) {
	fixedRawPayload, _ := json.Marshal(&AliasPayload{
		Content: fixedContent, SenderID: fixedSenderID, SendAt: time.Now().UTC(),
	})
	suggested := []contract.NotificationChannel{contract.GatewayNotificationChannel, contract.EmailNotificationChannel}
	deliveryErr := assert.AnError

	decider := new(mockDecider)
	decider.On("Decide", mock.Anything, fixedRecipientID, suggested).Return(suggested)
	delivery := new(mockDeliveryService)
	delivery.On("Deliver", mock.Anything, fixedRecipientID, contract.GatewayNotificationChannel, mock.Anything).Return(nil)
	delivery.On("Deliver", mock.Anything, fixedRecipientID, contract.EmailNotificationChannel, mock.Anything).Return(deliveryErr)

	uc, _ := application.NewNotificationIntentCreatedUseCase(decider, delivery, noRetry())
	_, err := uc.Execute(context.Background(), &application.NotificationIntentCreatedInput{
		ID: fixedMessageID, RecipientID: fixedRecipientID,
		Channels: suggested, RawPayload: fixedRawPayload,
	})
	assert.Error(t, err)
	decider.AssertExpectations(t)
	delivery.AssertExpectations(t)
}

func TestExecute_DeciderReturnsEmpty(t *testing.T) {
	fixedRawPayload, _ := json.Marshal(&AliasPayload{
		Content: fixedContent, SenderID: fixedSenderID, SendAt: time.Now().UTC(),
	})
	suggested := []contract.NotificationChannel{contract.GatewayNotificationChannel}

	decider := new(mockDecider)
	decider.On("Decide", mock.Anything, fixedRecipientID, suggested).Return([]contract.NotificationChannel{})
	delivery := new(mockDeliveryService)

	uc, _ := application.NewNotificationIntentCreatedUseCase(decider, delivery, noRetry())
	_, err := uc.Execute(context.Background(), &application.NotificationIntentCreatedInput{
		ID: fixedMessageID, RecipientID: fixedRecipientID,
		Channels: suggested, RawPayload: fixedRawPayload,
	})
	assert.Error(t, err)
	decider.AssertExpectations(t)
	delivery.AssertNotCalled(t, "Deliver", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestExecute_RetryUntilSuccess(t *testing.T) {
	fixedRawPayload, _ := json.Marshal(&AliasPayload{
		Content: fixedContent, SenderID: fixedSenderID, SendAt: time.Now().UTC(),
	})
	suggested := []contract.NotificationChannel{contract.GatewayNotificationChannel}

	decider := new(mockDecider)
	decider.On("Decide", mock.Anything, fixedRecipientID, suggested).Return(suggested)

	delivery := new(mockDeliveryService)
	// First 2 attempts fail, 3rd succeeds (maxRetries=3, so attempt 0,1=fail, 2=success)
	delivery.On("Deliver", mock.Anything, fixedRecipientID, contract.GatewayNotificationChannel, mock.Anything).
		Return(assert.AnError).Once()
	delivery.On("Deliver", mock.Anything, fixedRecipientID, contract.GatewayNotificationChannel, mock.Anything).
		Return(assert.AnError).Once()
	delivery.On("Deliver", mock.Anything, fixedRecipientID, contract.GatewayNotificationChannel, mock.Anything).
		Return(nil).Once()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	uc, _ := application.NewNotificationIntentCreatedUseCase(decider, delivery, application.WithRetryConfig(3, time.Millisecond))
	_, err := uc.Execute(ctx, &application.NotificationIntentCreatedInput{
		ID: fixedMessageID, RecipientID: fixedRecipientID,
		Channels: suggested, RawPayload: fixedRawPayload,
	})
	assert.NoError(t, err)
	decider.AssertExpectations(t)
	delivery.AssertExpectations(t)
}

func TestExecute_RetryExhausted(t *testing.T) {
	fixedRawPayload, _ := json.Marshal(&AliasPayload{
		Content: fixedContent, SenderID: fixedSenderID, SendAt: time.Now().UTC(),
	})
	suggested := []contract.NotificationChannel{contract.GatewayNotificationChannel}

	decider := new(mockDecider)
	decider.On("Decide", mock.Anything, fixedRecipientID, suggested).Return(suggested)

	delivery := new(mockDeliveryService)
	// All attempts fail (maxRetries=2 → 3 total calls)
	delivery.On("Deliver", mock.Anything, fixedRecipientID, contract.GatewayNotificationChannel, mock.Anything).
		Return(assert.AnError).Times(3)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	uc, _ := application.NewNotificationIntentCreatedUseCase(decider, delivery, application.WithRetryConfig(2, time.Millisecond))
	_, err := uc.Execute(ctx, &application.NotificationIntentCreatedInput{
		ID: fixedMessageID, RecipientID: fixedRecipientID,
		Channels: suggested, RawPayload: fixedRawPayload,
	})
	assert.Error(t, err)
	decider.AssertExpectations(t)
	delivery.AssertExpectations(t)
}
