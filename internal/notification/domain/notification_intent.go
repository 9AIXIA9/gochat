package domain

import (
	"encoding/json"
	"fmt"
	"gochat/internal/shared/command"
	"gochat/internal/shared/contract"
)

type NotificationIntentID string

func (id NotificationIntentID) String() string {
	return string(id)
}

const ActionPushNotification command.Action = "push_notification"

// DeliveryStatus tracks the lifecycle of a single channel delivery.
type DeliveryStatus int

const (
	DeliveryPending DeliveryStatus = iota
	DeliverySucceeded
	DeliveryFailed
)

func (s DeliveryStatus) String() string {
	switch s {
	case DeliveryPending:
		return "pending"
	case DeliverySucceeded:
		return "succeeded"
	case DeliveryFailed:
		return "failed"
	default:
		return "unknown"
	}
}

// ChannelDelivery tracks the delivery result for a single channel.
type ChannelDelivery struct {
	channel contract.NotificationChannel
	status  DeliveryStatus
	err     error
	retries int
}

func NewChannelDelivery(channel contract.NotificationChannel) ChannelDelivery {
	return ChannelDelivery{
		channel: channel,
		status:  DeliveryPending,
	}
}

func (d *ChannelDelivery) Channel() contract.NotificationChannel { return d.channel }
func (d *ChannelDelivery) Status() DeliveryStatus                { return d.status }
func (d *ChannelDelivery) Err() error                            { return d.err }
func (d *ChannelDelivery) Retries() int                          { return d.retries }

func (d *ChannelDelivery) markSucceeded() {
	d.status = DeliverySucceeded
	d.err = nil
}

func (d *ChannelDelivery) markFailed(err error) {
	d.status = DeliveryFailed
	d.err = err
	d.retries++
}

// NotificationIntent represents a delivery intention.
// It records what channels the producer suggested and what channels
// the notification context decided to use, along with delivery results.
type NotificationIntent struct {
	id                NotificationIntentID
	suggestedChannels []contract.NotificationChannel // what the producer wanted
	decidedChannels   []contract.NotificationChannel // what notification decided after strategy
	rawPayload        json.RawMessage
	deliveries        map[contract.NotificationChannel]*ChannelDelivery
}

// LoadNotificationIntent creates an intent from persisted data (all fields known).
func LoadNotificationIntent(
	id NotificationIntentID,
	suggestedChannels []contract.NotificationChannel,
	decidedChannels []contract.NotificationChannel,
	rawPayload json.RawMessage,
) *NotificationIntent {
	n := &NotificationIntent{
		id:                id,
		suggestedChannels: suggestedChannels,
		decidedChannels:   decidedChannels,
		rawPayload:        rawPayload,
		deliveries:        make(map[contract.NotificationChannel]*ChannelDelivery, len(decidedChannels)),
	}
	for _, ch := range decidedChannels {
		n.deliveries[ch] = &ChannelDelivery{channel: ch, status: DeliveryPending}
	}
	return n
}

// NewNotificationIntent creates a new intent for a notification being sent now.
// suggestedChannels come from the producer; decidedChannels are determined by DeliveryDecider.
func NewNotificationIntent(
	id NotificationIntentID,
	suggestedChannels []contract.NotificationChannel,
	decidedChannels []contract.NotificationChannel,
	rawPayload json.RawMessage,
) *NotificationIntent {
	return LoadNotificationIntent(id, suggestedChannels, decidedChannels, rawPayload)
}

func (n *NotificationIntent) ID() NotificationIntentID {
	return n.id
}

// SuggestedChannels returns the channels the producer preferred.
func (n *NotificationIntent) SuggestedChannels() []contract.NotificationChannel {
	return n.suggestedChannels
}

// DecidedChannels returns the channels notification actually decided to use.
func (n *NotificationIntent) DecidedChannels() []contract.NotificationChannel {
	return n.decidedChannels
}

func (n *NotificationIntent) RawPayload() json.RawMessage {
	return n.rawPayload
}

// MarkDelivered records a successful delivery for the given channel.
func (n *NotificationIntent) MarkDelivered(channel contract.NotificationChannel) error {
	d, ok := n.deliveries[channel]
	if !ok {
		return fmt.Errorf("channel %q not found in notification intent", channel)
	}
	d.markSucceeded()
	return nil
}

// MarkFailed records a failed delivery for the given channel.
func (n *NotificationIntent) MarkFailed(channel contract.NotificationChannel, err error) error {
	d, ok := n.deliveries[channel]
	if !ok {
		return fmt.Errorf("channel %q not found in notification intent", channel)
	}
	d.markFailed(err)
	return nil
}

// Delivery returns the delivery status for a specific channel.
func (n *NotificationIntent) Delivery(channel contract.NotificationChannel) (*ChannelDelivery, error) {
	d, ok := n.deliveries[channel]
	if !ok {
		return nil, fmt.Errorf("channel %q not found in notification intent", channel)
	}
	return d, nil
}

// AllDeliveries returns all channel delivery results.
func (n *NotificationIntent) AllDeliveries() []*ChannelDelivery {
	result := make([]*ChannelDelivery, 0, len(n.deliveries))
	for _, d := range n.deliveries {
		result = append(result, d)
	}
	return result
}

// IsAllDelivered returns true if every decided channel has been delivered successfully.
func (n *NotificationIntent) IsAllDelivered() bool {
	for _, d := range n.deliveries {
		if d.status != DeliverySucceeded {
			return false
		}
	}
	return true
}
