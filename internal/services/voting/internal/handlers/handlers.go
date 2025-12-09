package handlers

import (
	"context"
	"fmt"
	"sync"

	pb_poll "gitlab.crja72.ru/16-go/poll-platform/internal/proto/poll"
	pb "gitlab.crja72.ru/16-go/poll-platform/internal/proto/voting"
	config "gitlab.crja72.ru/16-go/poll-platform/internal/services/voting/internal/config"
	r "gitlab.crja72.ru/16-go/poll-platform/internal/services/voting/internal/repository"

	// "go.uber.org/zap"
	// "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	logger_key = "voting_logger"
)

type VotingService struct {
	pb.VotingServiceServer
	mu         sync.Mutex
	DB         *r.VotingDataBase
	PollClient pb_poll.PollServiceClient
	Config     *config.Config
}

func (v *VotingService) CountVote(ctx context.Context, req *pb.CountVoteRequest) (*pb.CountVoteResponse, error) {
	if req.PollID == "" {
		return &pb.CountVoteResponse{}, status.Error(codes.InvalidArgument, "id cannot be empty")
	}

	v.mu.Lock()
	defer v.mu.Unlock()

	// req.Access
	poll_response, err := v.PollClient.GetPoll(ctx, &pb_poll.GetPollRequest{ID: req.PollID, Access: req.Access})
	if poll_response == nil {
		return &pb.CountVoteResponse{}, status.Error(codes.Internal, "poll_response cannot be empty")
	}
	if err != nil {
		return &pb.CountVoteResponse{}, status.Error(codes.Internal, err.Error())
	}

	err = v.validateAnswers(poll_response.Poll.Questions, req.Answers)
	if err != nil {
		return &pb.CountVoteResponse{}, status.Error(codes.Internal, err.Error())
	}

	id, err := v.DB.CountVote(ctx, req.PollID, req.Answers)
	if err != nil {
		return &pb.CountVoteResponse{}, status.Error(codes.Internal, err.Error())
	}

	return &pb.CountVoteResponse{ID: id}, nil
}

func (v *VotingService) GetVote(ctx context.Context, req *pb.GetVoteRequest) (*pb.GetVoteResponse, error) {
	if req.ID == "" {
		return &pb.GetVoteResponse{}, status.Error(codes.InvalidArgument, "id cannot be empty")
	}
	if req.PollID == "" {
		return &pb.GetVoteResponse{}, status.Error(codes.InvalidArgument, "id cannot be empty")
	}
	// req.Access
	v.mu.Lock()
	defer v.mu.Unlock()
	vote, err := v.DB.GetVote(ctx, req.ID, req.PollID)
	if err != nil {
		return &pb.GetVoteResponse{}, status.Error(codes.NotFound, err.Error())
	} else {
		return &pb.GetVoteResponse{Vote: vote}, nil
	}
}

func (v *VotingService) GetListVotes(ctx context.Context, req *pb.GetListVotesRequest) (*pb.GetListVotesResponse, error) {
	//req.Access
	if req.PollID == "" {
		return &pb.GetListVotesResponse{}, status.Error(codes.InvalidArgument, "id cannot be empty")
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	votes := make([]*pb.Vote, 0)
	list_votes, err := v.DB.GetListVotes(ctx, req.PollID)
	if err != nil {
		return &pb.GetListVotesResponse{}, err
	}
	for _, vote := range list_votes {
		votes = append(votes, &pb.Vote{PollID: vote.PollID, ID: vote.ID, Answers: vote.Answers})
	}
	return &pb.GetListVotesResponse{Votes: votes}, nil
}

func (v *VotingService) validateAnswers(questions []*pb_poll.Question, answers []*pb.Answer) error {
	if len(questions) != len(answers) {
		return fmt.Errorf("number of answers (%d) does not match number of questions (%d)",
			len(answers), len(questions))
	}

	for i, question := range questions {
		answer := answers[i]

		switch question.Type {
		case pb_poll.QuestionType_SINGLE:
			if len(answer.SelectedAnswers) != 1 {
				return fmt.Errorf("invalid answer '%s' for question '%s'", answer, question.Question)
			}

			found := false
			for _, answer_option := range question.Answers {
				if answer_option == answer.SelectedAnswers[0] {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("invalid answer '%s' for question '%s'",
					answer, question.Question)
			}

		case pb_poll.QuestionType_MULTIPLE:
			found := 0
			for _, answer_selected := range answer.SelectedAnswers {
				for _, answer_option := range question.Answers {
					if answer_option == answer_selected {
						found++
					}
				}
			}
			if found != len(answer.SelectedAnswers) && found != 0 {
				return fmt.Errorf("invalid answer '%s' for question '%s'",
					answer, question.Question)
			}

		case pb_poll.QuestionType_TEXT:
			if answer.TextAnswer == "" {
				return fmt.Errorf("text answer cannot be empty")
			}

		default:
			return fmt.Errorf("unknown question type: %v", question.Type)
		}
	}

	return nil
}

/*
func (v *VotingService) RegistLoggerInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		ctx = WithLogger(ctx, logger)
		return handler(ctx, req)
	}
}

func (v *VotingService) LoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		resp, err = handler(ctx, req)
		logger := ctx.Value(logger_key).(*zap.Logger)
		if err != nil {
			logger.Error(err.Error())
		} else {
			logger.Info("successful completion")
		}

		return resp, err
	}
}

func WithLogger(ctx context.Context, logger *zap.Logger) context.Context {
	return context.WithValue(ctx, logger_key, logger)
}*/

/*
Добавить ошибку при ненахождении опроса по id
В интерсепторы можно будет добавить некоторые паттерны отказоустойчивости (retry, timeout)
*/
