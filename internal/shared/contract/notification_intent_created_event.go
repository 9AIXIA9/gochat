package contract

import (
	"encoding/json"
	myErrors "gochat/internal/shared/errors"
	"gochat/internal/shared/event"
	"gochat/internal/shared/kernel"
)

const TopicNotificationIntentCreated event.Topic = "notification_intent.created"

var _ event.SpecificEvent = (*NotificationIntentCreatedEvent)(nil)

type NotificationIntentCreatedEvent struct {
	*event.StandardEvent
	channels   []NotificationChannel
	rawPayload json.RawMessage
}

func NewNotificationIntentCreatedEvent(
	recipientID kernel.UserID,
	channels []NotificationChannel,
	rawPayload json.RawMessage,
	generator event.IDGenerator,
) (*NotificationIntentCreatedEvent, error) {
	e := &NotificationIntentCreatedEvent{
		channels:   channels,
		rawPayload: rawPayload,
	}
	payload, err := e.Marshal()
	if err != nil {
		return nil, err
	}
	
	e.StandardEvent = event.NewStandardEvent(
		kernel.ID(recipientID),
		TopicNotificationIntentCreated,
		payload,
		generator,
	)
	return e, nil
}

func ToNotificationIntentCreatedEvent(ev event.Event) (*NotificationIntentCreatedEvent, error) {
	if ev.Topic() != TopicNotificationIntentCreated {
		return nil, myErrors.ErrWrongEventTopic
	}
	e := &NotificationIntentCreatedEvent{StandardEvent: event.LoadStandardEventFromEvent(ev)}
	if len(ev.Payload()) > 0 {
		if err := e.Unmarshal(ev.Payload()); err != nil {
			return nil, err
		}
	}
	return e, nil
}

func (e *NotificationIntentCreatedEvent) Channels() []NotificationChannel {
	return e.channels
}

func (e *NotificationIntentCreatedEvent) RawPayload() []byte {
	return e.rawPayload
}

func (e *NotificationIntentCreatedEvent) Marshal() ([]byte, error) {
	type Alias struct {
		Channels   []NotificationChannel
		RawPayload json.RawMessage
	}
	return json.Marshal(&Alias{
		Channels:   e.channels,
		RawPayload: e.rawPayload,
	})
}

func (e *NotificationIntentCreatedEvent) Unmarshal([]byte) error {
	type Alias struct {
		Channels   []NotificationChannel
		RawPayload json.RawMessage
	}
	var tmp Alias
	if err := json.Unmarshal(e.Payload(), &tmp); err != nil {
		return err
	}
	e.channels = tmp.Channels
	e.rawPayload = tmp.RawPayload
	return nil
}
