package redis

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type CircuitBreakerState int

const (
	StateClosed CircuitBreakerState = iota
	StateOpen
	StateHalfOpen
)

type CircuitBreaker struct {
	state              atomic.Value
	failureCount       atomic.Int32
	successCount       atomic.Int32
	lastFailureTime    atomic.Value
	threshold          int32
	resetTimeout       time.Duration
}

func NewCircuitBreaker(threshold int, resetTimeout time.Duration) *CircuitBreaker {
	cb := &CircuitBreaker{
		threshold:    int32(threshold),
		resetTimeout: resetTimeout,
	}
	cb.state.Store(StateClosed)
	return cb
}

func (cb *CircuitBreaker) CanExecute() bool {
	state := cb.getState()
	
	switch state {
	case StateClosed:
		return true
	case StateOpen:
		if lastFailure, ok := cb.lastFailureTime.Load().(time.Time); ok {
			if time.Since(lastFailure) > cb.resetTimeout {
				cb.setState(StateHalfOpen)
				cb.successCount.Store(0)
				return true
			}
		}
		return false
	case StateHalfOpen:
		return true
	default:
		return false
	}
}

func (cb *CircuitBreaker) RecordSuccess() {
	state := cb.getState()
	
	switch state {
	case StateClosed:
		cb.failureCount.Store(0)
	case StateHalfOpen:
		cb.setState(StateClosed)
		cb.failureCount.Store(0)
		cb.successCount.Store(0)
	}
}

func (cb *CircuitBreaker) RecordFailure() {
	state := cb.getState()
	failures := cb.failureCount.Add(1)
	
	cb.lastFailureTime.Store(time.Now())
	
	switch state {
	case StateClosed:
		if failures >= cb.threshold {
			cb.setState(StateOpen)
		}
	case StateHalfOpen:
		cb.setState(StateOpen)
	}
}

func (cb *CircuitBreaker) getState() CircuitBreakerState {
	return cb.state.Load().(CircuitBreakerState)
}

func (cb *CircuitBreaker) setState(state CircuitBreakerState) {
	cb.state.Store(state)
}

func (cb *CircuitBreaker) Status() map[string]interface{} {
	state := cb.getState()
	stateStr := "unknown"
	switch state {
	case StateClosed:
		stateStr = "closed"
	case StateOpen:
		stateStr = "open"
	case StateHalfOpen:
		stateStr = "half-open"
	}

	return map[string]interface{}{
		"state":          stateStr,
		"failures":       cb.failureCount.Load(),
		"threshold":      cb.threshold,
		"reset_timeout":  cb.resetTimeout.String(),
		"last_failure":   cb.lastFailureTime.Load(),
	}
}

type RetryPolicy struct {
	maxRetries int
	baseDelay  time.Duration
	maxDelay   time.Duration
	jitter     float64
}

func NewRetryPolicy(maxRetries int) *RetryPolicy {
	if maxRetries < 0 {
		maxRetries = 3
	}
	return &RetryPolicy{
		maxRetries: maxRetries,
		baseDelay:  100 * time.Millisecond,
		maxDelay:   10 * time.Second,
		jitter:     0.1,
	}
}

func (rp *RetryPolicy) Execute(ctx context.Context, fn func() error) error {
	var lastErr error
	
	for attempt := 0; attempt <= rp.maxRetries; attempt++ {
		select {
		case <-ctx.Done():
			return fmt.Errorf("context cancelled: %w", ctx.Err())
		default:
		}

		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		if attempt == rp.maxRetries {
			break
		}

		delay := rp.calculateBackoff(attempt)
		
		select {
		case <-time.After(delay):
			continue
		case <-ctx.Done():
			return fmt.Errorf("context cancelled during retry: %w", ctx.Err())
		}
	}

	return fmt.Errorf("max retries exceeded: %w", lastErr)
}

func (rp *RetryPolicy) calculateBackoff(attempt int) time.Duration {
	multiplier := 1 << uint(attempt)
	delay := time.Duration(multiplier) * rp.baseDelay

	if delay > rp.maxDelay {
		delay = rp.maxDelay
	}

	jitterAmount := time.Duration(float64(delay) * rp.jitter)
	jitterValue := time.Duration((int64(jitterAmount) % 2) - int64(jitterAmount))
	delay += jitterValue

	return delay
}

type TimeoutConfig struct {
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	DefaultTTL   time.Duration
}

func DefaultTimeoutConfig() *TimeoutConfig {
	return &TimeoutConfig{
		ReadTimeout:  500 * time.Millisecond,
		WriteTimeout: 500 * time.Millisecond,
		DefaultTTL:   24 * time.Hour,
	}
}

type BulkheadConfig struct {
	MaxConcurrent int
	Timeout       time.Duration
}

type BulkheadExecutor struct {
	semaphore chan struct{}
	timeout   time.Duration
}

func NewBulkheadExecutor(maxConcurrent int, timeout time.Duration) *BulkheadExecutor {
	return &BulkheadExecutor{
		semaphore: make(chan struct{}, maxConcurrent),
		timeout:   timeout,
	}
}

func (be *BulkheadExecutor) Execute(ctx context.Context, fn func() error) error {
	ctx, cancel := context.WithTimeout(ctx, be.timeout)
	defer cancel()

	select {
	case be.semaphore <- struct{}{}:
		defer func() { <-be.semaphore }()
		return fn()
	case <-ctx.Done():
		return fmt.Errorf("bulkhead timeout: %w", ctx.Err())
	}
}

type Fallback struct {
	memoryBuffer map[string]interface{}
	mu           sync.RWMutex
	maxSize      int
}

func NewFallback(maxSize int) *Fallback {
	return &Fallback{
		memoryBuffer: make(map[string]interface{}),
		maxSize:      maxSize,
	}
}

func (f *Fallback) Store(key string, value interface{}) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if len(f.memoryBuffer) >= f.maxSize {
		return fmt.Errorf("fallback buffer full: %d items", len(f.memoryBuffer))
	}

	f.memoryBuffer[key] = value
	return nil
}

func (f *Fallback) Get(key string) (interface{}, bool) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	val, ok := f.memoryBuffer[key]
	return val, ok
}

func (f *Fallback) Clear() {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.memoryBuffer = make(map[string]interface{})
}

func (f *Fallback) Size() int {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return len(f.memoryBuffer)
}