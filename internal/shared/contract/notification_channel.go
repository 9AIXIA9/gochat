package contract

type NotificationChannel string

func (n NotificationChannel) String() string {
	return string(n)
}

func (n NotificationChannel) IsValid() bool {
	switch n {
	case GatewayNotificationChannel, EmailNotificationChannel:
		return true
	default:
		return false
	}
}

const (
	GatewayNotificationChannel NotificationChannel = "gateway"
	EmailNotificationChannel   NotificationChannel = "email"
)
