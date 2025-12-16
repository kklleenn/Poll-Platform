package usecase

import (
	"context"

	"gitlab.crja72.ru/16-go/poll-platform/internal/services/analytics/internal/domain/entity"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/analytics/internal/repository"
	"go.uber.org/zap"
)

type AnalyticsUseCase struct {
	repo   repository.AnalyticsRepository
	redis  repository.AnalyticsStore
	logger *zap.Logger
}

func NewAnalyticsUseCase(repo repository.AnalyticsRepository, logger *zap.Logger, redis repository.AnalyticsStore) *AnalyticsUseCase {
	return &AnalyticsUseCase{
		repo:   repo,
		logger: logger,
		redis:  redis,
	}
}

func (au *AnalyticsUseCase) RecordSessionStart(ctx context.Context, event *entity.AnalyticsEvent) error {
	return au.repo.RecordSessionStart(ctx, event)
}

func (au *AnalyticsUseCase) RecordQuestionTiming(ctx context.Context, sessionID, questionID string, durationMs int64) error {
	return au.repo.RecordQuestionTiming(ctx, sessionID, questionID, durationMs)
}

func (au *AnalyticsUseCase) RecordSessionCompletion(ctx context.Context, sessionID string) error {
	return au.repo.RecordSessionCompletion(ctx, sessionID)
}

func (au *AnalyticsUseCase) GetPollStats(ctx context.Context, pollID string) (*entity.PollAnalyticsStats, error) {
	stats, err := au.repo.GetPollStats(ctx, pollID)
	if err != nil {
		au.logger.Error("failed to get poll stats",
			zap.String("poll_id", pollID),
			zap.Error(err),
		)
		return nil, err
	}
	return stats, nil
}

func (au *AnalyticsUseCase) IncrementDeviceCount(ctx context.Context, pollID, deviceType string) error {
	return au.repo.IncrementDeviceCount(ctx, pollID, deviceType)
}

func (au *AnalyticsUseCase) IncrementCountryCount(ctx context.Context, pollID, country string) error {
	return au.repo.IncrementCountryCount(ctx, pollID, country)
}
