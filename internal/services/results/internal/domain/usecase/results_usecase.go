package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	pb_poll "gitlab.crja72.ru/16-go/poll-platform/internal/proto/poll"
	pb_voting "gitlab.crja72.ru/16-go/poll-platform/internal/proto/voting"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/results/internal/domain/entity"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/results/internal/repository"
)

type ResultsUseCase interface {
	SummarizeResults(ctx context.Context, pollID, accessToken string) (*entity.PollSummary, error)
}

type resultsUseCase struct {
	repo         repository.ResultsRepository
	pollClient   pb_poll.PollServiceClient
	votingClient pb_voting.VotingServiceClient
	resultsCache repository.ResultsCache
}

func NewResultsUseCase(
	repo repository.ResultsRepository,
	pollClient pb_poll.PollServiceClient,
	votingClient pb_voting.VotingServiceClient,
	resultsCache repository.ResultsCache,
) ResultsUseCase {
	return &resultsUseCase{
		repo:         repo,
		pollClient:   pollClient,
		votingClient: votingClient,
		resultsCache: resultsCache,
	}
}

func (uc *resultsUseCase) SummarizeResults(ctx context.Context, pollID, accessToken string) (*entity.PollSummary, error) {
	cachedData, err := uc.resultsCache.GetCachedResults(ctx, pollID)
	if err == nil {
		summary := &entity.PollSummary{}
		if err := json.Unmarshal([]byte(cachedData), summary); err == nil {
			return summary, nil
		} else {

		}
	}
	pollResp, err := uc.pollClient.GetPoll(ctx, &pb_poll.GetPollRequest{
		ID:     pollID,
		Access: accessToken,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get poll: %w", err)
	}

	if pollResp == nil || pollResp.Poll == nil {
		return nil, fmt.Errorf("poll not found: %s", pollID)
	}

	votesResp, err := uc.votingClient.GetListVotes(ctx, &pb_voting.GetListVotesRequest{
		PollID: pollID,
		Access: accessToken,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get votes: %w", err)
	}

	if votesResp == nil || len(votesResp.Votes) == 0 {
		return nil, fmt.Errorf("no votes found for poll: %s", pollID)
	}

	totalVotes := len(votesResp.Votes)
	questionResults := uc.calculateResults(pollResp.Poll, votesResp.Votes)

	summary := &entity.PollSummary{
		PollID:          pollID,
		PollName:        pollResp.Poll.Name,
		TotalVotes:      totalVotes,
		QuestionResults: questionResults,
	}

	go uc.resultsCache.CacheResults(ctx, pollID, summary, 24*time.Hour)

	return summary, nil
}

func (uc *resultsUseCase) calculateResults(
	poll *pb_poll.Poll,
	votes []*pb_voting.Vote,
) []entity.QuestionResult {
	questionResults := make([]entity.QuestionResult, 0, len(poll.Questions))

	for _, question := range poll.Questions {
		answerCounts := make(map[string]int)
		totalResponses := 0

		for _, vote := range votes {
			for _, answer := range vote.Answers {
				if answer.ID == question.ID {
					totalResponses++
					for _, selectedAnswer := range answer.SelectedAnswers {
						answerCounts[selectedAnswer]++
					}
					if answer.TextAnswer != "" {
						answerCounts[answer.TextAnswer]++
					}
				}
			}
		}

		answerResults := make([]entity.AnswerResult, 0, len(question.Answers))
		for _, answerText := range question.Answers {
			count := answerCounts[answerText]
			percentage := float32(0)
			if totalResponses > 0 {
				percentage = float32(count) / float32(totalResponses) * 100
			}

			answerResults = append(answerResults, entity.AnswerResult{
				AnswerID:   answerText,
				AnswerText: answerText,
				Count:      count,
				Percentage: percentage,
			})
		}

		questionResult := entity.QuestionResult{
			QuestionID:     question.ID,
			QuestionText:   question.Question,
			QuestionType:   question.Type.String(),
			TotalResponses: totalResponses,
			AnswerResults:  answerResults,
		}

		questionResults = append(questionResults, questionResult)
	}

	return questionResults
}
