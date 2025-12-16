package repository

import (
	"context"
	"fmt"
	"time"

	redis_client "gitlab.crja72.ru/16-go/poll-platform/pkg/redis"
	"go.uber.org/zap"
)

type VoteStore struct {
	client *redis_client.Client
	logger *zap.Logger
}

func NewVoteStore(client *redis_client.Client, logger *zap.Logger) *VoteStore {
	return &VoteStore{
		client: client,
		logger: logger,
	}
}

func (vs *VoteStore) RecordVote(ctx context.Context, pollID, userID string, ttl time.Duration) (bool, error) {
	voteKey := fmt.Sprintf("vote:%s:%s", pollID, userID)

	success, err := vs.client.SetNX(ctx, voteKey, "voted", ttl)

	if err != nil {
		vs.logger.Error("failed to record vote",
			zap.String("poll_id", pollID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return false, err
	}

	if !success {
		vs.logger.Warn("user already voted",
			zap.String("poll_id", pollID),
			zap.String("user_id", userID),
		)
	} else {
		vs.logger.Debug("vote recorded",
			zap.String("poll_id", pollID),
			zap.String("user_id", userID),
		)
	}

	return success, nil
}

func (vs *VoteStore) HasVoted(ctx context.Context, pollID, userID string) (bool, error) {
	voteKey := fmt.Sprintf("vote:%s:%s", pollID, userID)
	_, err := vs.client.Get(ctx, voteKey)

	if err != nil {
		return false, nil
	}

	return true, nil
}

func (vs *VoteStore) RecordAnonymousVote(ctx context.Context, pollID, fingerprint string, ttl time.Duration) (bool, error) {
	voteKey := fmt.Sprintf("vote:%s:fp:%s", pollID, fingerprint)
	success, err := vs.client.SetNX(ctx, voteKey, "voted", ttl)

	if err != nil {
		vs.logger.Error("failed to record anonymous vote",
			zap.String("poll_id", pollID),
			zap.Error(err),
		)
		return false, err
	}

	return success, nil
}

func (vs *VoteStore) IncrementOptionCount(ctx context.Context, pollID, optionID string) (int64, error) {
	countKey := fmt.Sprintf("poll:%s:option:%s:count", pollID, optionID)
	count, err := vs.client.Increment(ctx, countKey, 1)

	if err != nil {
		vs.logger.Error("failed to increment option count",
			zap.String("poll_id", pollID),
			zap.String("option_id", optionID),
			zap.Error(err),
		)
		return 0, err
	}

	return count, nil
}

func (vs *VoteStore) IncrementPollVoteCount(ctx context.Context, pollID string) (int64, error) {
	totalKey := fmt.Sprintf("poll:%s:total_votes", pollID)
	count, err := vs.client.Increment(ctx, totalKey, 1)

	if err != nil {
		vs.logger.Error("failed to increment poll vote count",
			zap.String("poll_id", pollID),
			zap.Error(err),
		)
		return 0, err
	}

	return count, nil
}

func (vs *VoteStore) GetVoteCounts(ctx context.Context, pollID string, optionIDs []string) (map[string]int64, error) {
	counts := make(map[string]int64)

	for _, optionID := range optionIDs {
		countKey := fmt.Sprintf("poll:%s:option:%s:count", pollID, optionID)
		val, _ := vs.client.Get(ctx, countKey)

		var count int64
		fmt.Sscanf(val, "%d", &count)
		counts[optionID] = count
	}

	return counts, nil
}

func (vs *VoteStore) GetTotalVoteCount(ctx context.Context, pollID string) (int64, error) {
	totalKey := fmt.Sprintf("poll:%s:total_votes", pollID)
	val, _ := vs.client.Get(ctx, totalKey)

	var count int64
	fmt.Sscanf(val, "%d", &count)
	return count, nil
}
