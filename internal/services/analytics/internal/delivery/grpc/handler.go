package grpc

import (
	"context"

	"gitlab.crja72.ru/16-go/poll-platform/internal/proto/analytics"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/analytics/internal/domain/entity"
	usecase "gitlab.crja72.ru/16-go/poll-platform/internal/services/analytics/internal/domain/usecase"
	"go.uber.org/zap"
)

type AnalyticsHandler struct {
	analytics.UnimplementedAnalyticsServiceServer
	useCase *usecase.AnalyticsUseCase
	logger  *zap.Logger
}

func NewAnalyticsHandler(useCase *usecase.AnalyticsUseCase, logger *zap.Logger) *AnalyticsHandler {
	return &AnalyticsHandler{
		useCase: useCase,
		logger:  logger,
	}
}

func (h *AnalyticsHandler) RecordSessionStart(ctx context.Context, req *analytics.RecordSessionStartRequest) (*analytics.Empty, error) {
	event := &entity.AnalyticsEvent{
		SessionID: req.SessionId,
		PollID:    req.PollId,
		UserID:    req.UserId,
		Metadata: map[string]interface{}{
			"user_agent": req.UserAgent,
			"ip_address": req.IpAddress,
		},
	}

	err := h.useCase.RecordSessionStart(ctx, event)
	if err != nil {
		h.logger.Error("failed to record session start", zap.Error(err))
		return nil, err
	}

	return &analytics.Empty{}, nil
}

func (h *AnalyticsHandler) RecordQuestionTiming(ctx context.Context, req *analytics.RecordQuestionTimingRequest) (*analytics.Empty, error) {
	err := h.useCase.RecordQuestionTiming(ctx, req.SessionId, req.QuestionId, req.DurationMs)
	if err != nil {
		h.logger.Error("failed to record question timing", zap.Error(err))
		return nil, err
	}

	return &analytics.Empty{}, nil
}

func (h *AnalyticsHandler) GetPollStats(ctx context.Context, req *analytics.GetPollStatsRequest) (*analytics.PollStatsResponse, error) {
	stats, err := h.useCase.GetPollStats(ctx, req.PollId)
	if err != nil {
		h.logger.Error("failed to get poll stats", zap.Error(err))
		return nil, err
	}

	return &analytics.PollStatsResponse{
		PollId:             stats.PollID,
		TotalSessions:      stats.TotalSessions,
		CompletedSessions:  stats.CompletedSessions,
		AbandonedSessions:  stats.AbandonedSessions,
		AverageTimePerVote: stats.AverageTimePerVote,
	}, nil
}

func (h *AnalyticsHandler) IncrementDeviceCount(ctx context.Context, req *analytics.IncrementCountRequest) (*analytics.Empty, error) {
	err := h.useCase.IncrementDeviceCount(ctx, req.PollId, req.Value)
	if err != nil {
		h.logger.Error("failed to increment device count", zap.Error(err))
		return nil, err
	}

	return &analytics.Empty{}, nil
}

func (h *AnalyticsHandler) IncrementCountryCount(ctx context.Context, req *analytics.IncrementCountRequest) (*analytics.Empty, error) {
	err := h.useCase.IncrementCountryCount(ctx, req.PollId, req.Value)
	if err != nil {
		h.logger.Error("failed to increment country count", zap.Error(err))
		return nil, err
	}

	return &analytics.Empty{}, nil
}
