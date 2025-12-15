package redis

import (
	"context"
	"fmt"
	"time"
)

type HealthStatus struct {
	Status    string        `json:"status"`
	Message   string        `json:"message"`
	Ping      time.Duration `json:"ping_ms"`
	Timestamp time.Time     `json:"timestamp"`
}

func (c *Client) CheckHealth(ctx context.Context) *HealthStatus {
	start := time.Now()

	err := c.Health(ctx)
	duration := time.Since(start)

	status := &HealthStatus{
		Ping:      duration,
		Timestamp: time.Now(),
	}

	if err != nil {
		status.Status = "down"
		status.Message = fmt.Sprintf("Redis unavailable: %v", err)
		return status
	}

	if !c.circuitBreaker.CanExecute() {
		status.Status = "degraded"
		status.Message = "Circuit breaker is open"
		return status
	}

	status.Status = "healthy"
	status.Message = "OK"
	return status
}
