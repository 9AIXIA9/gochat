package online

import (
	"context"
	"gochat/internal/gateway/core"
	"gochat/internal/notification/domain"
	"gochat/internal/shared/kernel"
)

var _ domain.UserOnlineChecker = (*GatewaySessionChecker)(nil)

// GatewaySessionChecker checks online status via the WebSocket session manager.
type GatewaySessionChecker struct {
	manager *core.Manager
}

func NewGatewaySessionChecker(manager *core.Manager) *GatewaySessionChecker {
	return &GatewaySessionChecker{manager: manager}
}

func (c *GatewaySessionChecker) IsOnline(ctx context.Context, userID kernel.UserID) bool {
	_, ok := c.manager.GetByUserID(userID)
	return ok
}
