package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.crja72.ru/16-go/poll-platform/pkg/patterns"
	"go.uber.org/zap"
)

type Config struct {
	Host     string
	Port     int
	Password string
	DB       int

	MaxRetries   int
	PoolSize     int
	MinIdleConns int
	MaxConnAge   time.Duration
	PoolTimeout  time.Duration
	IdleTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration

	CircuitBreakerThreshold int
	CircuitBreakerTimeout   time.Duration
}

func DefaultConfig() *Config {
	return &Config{
		Host:                    "localhost",
		Port:                    6379,
		DB:                      0,
		MaxRetries:              3,
		PoolSize:                10,
		MinIdleConns:            5,
		MaxConnAge:              time.Hour,
		PoolTimeout:             4 * time.Second,
		IdleTimeout:             5 * time.Minute,
		ReadTimeout:             500 * time.Millisecond,
		WriteTimeout:            500 * time.Millisecond,
		CircuitBreakerThreshold: 5,
		CircuitBreakerTimeout:   30 * time.Second,
	}
}

type Client struct {
	client         *redis.Client
	circuitBreaker *patterns.CircuitBreaker
	retryPolicy    *patterns.RetryPolicy
	logger         *zap.Logger
	config         *Config
}

func NewClient(ctx context.Context, config *Config, logger *zap.Logger) (*Client, error) {
	if config == nil {
		config = DefaultConfig()
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", config.Host, config.Port),
		Password:     config.Password,
		DB:           config.DB,
		MaxRetries:   config.MaxRetries,
		PoolSize:     config.PoolSize,
		MinIdleConns: config.MinIdleConns,
		PoolTimeout:  config.PoolTimeout,
		ReadTimeout:  config.ReadTimeout,
		WriteTimeout: config.WriteTimeout,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Error("failed to connect to redis", zap.Error(err))
		return nil, fmt.Errorf("redis connection failed: %w", err)
	}

	c := &Client{
		client:         rdb,
		logger:         logger,
		config:         config,
		circuitBreaker: patterns.NewCircuitBreaker(config.CircuitBreakerThreshold, config.CircuitBreakerTimeout),
		retryPolicy:    patterns.NewRetryPolicy(config.MaxRetries),
	}

	logger.Info("redis client initialized",
		zap.String("addr", fmt.Sprintf("%s:%d", config.Host, config.Port)),
		zap.Int("pool_size", config.PoolSize),
	)

	return c, nil
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
	if !c.circuitBreaker.CanExecute() {
		return "", fmt.Errorf("circuit breaker open: redis unavailable")
	}

	start := time.Now()
	err := c.retryPolicy.Execute(ctx, func() error {
		cmd := c.client.Get(ctx, key)
		return cmd.Err()
	})

	duration := time.Since(start)
	if err != nil {
		c.circuitBreaker.RecordFailure()
		c.logger.Debug("redis get failed",
			zap.String("key", key),
			zap.Error(err),
			zap.Duration("duration", duration),
		)
		return "", err
	}

	c.circuitBreaker.RecordSuccess()
	val, _ := c.client.Get(ctx, key).Result()

	c.logger.Debug("redis get success",
		zap.String("key", key),
		zap.Duration("duration", duration),
	)

	return val, nil
}

func (c *Client) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if !c.circuitBreaker.CanExecute() {
		return fmt.Errorf("circuit breaker open: redis unavailable")
	}

	start := time.Now()
	err := c.retryPolicy.Execute(ctx, func() error {
		return c.client.Set(ctx, key, value, ttl).Err()
	})

	duration := time.Since(start)
	if err != nil {
		c.circuitBreaker.RecordFailure()
		c.logger.Debug("redis set failed",
			zap.String("key", key),
			zap.Error(err),
			zap.Duration("duration", duration),
		)
		return err
	}

	c.circuitBreaker.RecordSuccess()
	c.logger.Debug("redis set success",
		zap.String("key", key),
		zap.Duration("ttl", ttl),
		zap.Duration("duration", duration),
	)

	return nil
}

func (c *Client) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	if !c.circuitBreaker.CanExecute() {
		return false, fmt.Errorf("circuit breaker open: redis unavailable")
	}

	start := time.Now()
	var result bool
	err := c.retryPolicy.Execute(ctx, func() error {
		cmd := c.client.SetNX(ctx, key, value, ttl)
		var cmdErr error
		result, cmdErr = cmd.Result()
		return cmdErr
	})

	duration := time.Since(start)
	if err != nil {
		c.circuitBreaker.RecordFailure()
		c.logger.Debug("redis setnx failed",
			zap.String("key", key),
			zap.Error(err),
			zap.Duration("duration", duration),
		)
		return false, err
	}

	c.circuitBreaker.RecordSuccess()
	c.logger.Debug("redis setnx success",
		zap.String("key", key),
		zap.Bool("set", result),
		zap.Duration("duration", duration),
	)

	return result, nil
}

func (c *Client) Increment(ctx context.Context, key string, increment int64) (int64, error) {
	if !c.circuitBreaker.CanExecute() {
		return 0, fmt.Errorf("circuit breaker open: redis unavailable")
	}

	start := time.Now()
	var result int64
	err := c.retryPolicy.Execute(ctx, func() error {
		cmd := c.client.IncrBy(ctx, key, increment)
		var cmdErr error
		result, cmdErr = cmd.Result()
		return cmdErr
	})

	duration := time.Since(start)
	if err != nil {
		c.circuitBreaker.RecordFailure()
		c.logger.Debug("redis increment failed",
			zap.String("key", key),
			zap.Error(err),
			zap.Duration("duration", duration),
		)
		return 0, err
	}

	c.circuitBreaker.RecordSuccess()
	return result, nil
}

func (c *Client) HSet(ctx context.Context, key string, field string, value interface{}) error {
	if !c.circuitBreaker.CanExecute() {
		return fmt.Errorf("circuit breaker open: redis unavailable")
	}

	start := time.Now()
	err := c.retryPolicy.Execute(ctx, func() error {
		return c.client.HSet(ctx, key, field, value).Err()
	})

	duration := time.Since(start)
	if err != nil {
		c.circuitBreaker.RecordFailure()
		c.logger.Debug("redis hset failed",
			zap.String("key", key),
			zap.String("field", field),
			zap.Error(err),
			zap.Duration("duration", duration),
		)
		return err
	}

	c.circuitBreaker.RecordSuccess()
	return nil
}

func (c *Client) HGet(ctx context.Context, key string, field string) (string, error) {
	if !c.circuitBreaker.CanExecute() {
		return "", fmt.Errorf("circuit breaker open: redis unavailable")
	}

	start := time.Now()
	val, err := c.client.HGet(ctx, key, field).Result()

	duration := time.Since(start)
	if err != nil && err != redis.Nil {
		c.circuitBreaker.RecordFailure()
		c.logger.Debug("redis hget failed",
			zap.String("key", key),
			zap.String("field", field),
			zap.Error(err),
			zap.Duration("duration", duration),
		)
		return "", err
	}

	c.circuitBreaker.RecordSuccess()
	return val, nil
}

func (c *Client) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	if !c.circuitBreaker.CanExecute() {
		return nil, fmt.Errorf("circuit breaker open: redis unavailable")
	}

	start := time.Now()
	result, err := c.client.HGetAll(ctx, key).Result()

	duration := time.Since(start)
	if err != nil {
		c.circuitBreaker.RecordFailure()
		c.logger.Debug("redis hgetall failed",
			zap.String("key", key),
			zap.Error(err),
			zap.Duration("duration", duration),
		)
		return nil, err
	}

	c.circuitBreaker.RecordSuccess()
	return result, nil
}

func (c *Client) Delete(ctx context.Context, key string) error {
	if !c.circuitBreaker.CanExecute() {
		return fmt.Errorf("circuit breaker open: redis unavailable")
	}

	start := time.Now()
	err := c.retryPolicy.Execute(ctx, func() error {
		return c.client.Del(ctx, key).Err()
	})

	duration := time.Since(start)
	if err != nil {
		c.circuitBreaker.RecordFailure()
		c.logger.Debug("redis delete failed",
			zap.String("key", key),
			zap.Error(err),
			zap.Duration("duration", duration),
		)
		return err
	}

	c.circuitBreaker.RecordSuccess()
	return nil
}

func (c *Client) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	return c.client.Ping(ctx).Err()
}

func (c *Client) Close() error {
	return c.client.Close()
}

func (c *Client) Stats() redis.PoolStats {
	stats := c.client.PoolStats()
	if stats == nil {
		return redis.PoolStats{}
	}
	return *stats
}

func (c *Client) GetClient() *redis.Client {
	return c.client
}
