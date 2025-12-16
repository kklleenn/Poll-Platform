package handlers

import (
	"context"
	"fmt"
	"sync"
	"time"

	pb_auth "gitlab.crja72.ru/16-go/poll-platform/internal/proto/auth"
	pb_poll "gitlab.crja72.ru/16-go/poll-platform/internal/proto/poll"
	pb "gitlab.crja72.ru/16-go/poll-platform/internal/proto/voting"
	config "gitlab.crja72.ru/16-go/poll-platform/internal/services/voting/internal/config"
	r "gitlab.crja72.ru/16-go/poll-platform/internal/services/voting/internal/repository"
	"go.uber.org/zap"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	logger_key = "voting_logger"
	ttl        = 24 * time.Hour
)

type VotingService struct {
	pb.VotingServiceServer
	mu         sync.Mutex
	DB         *r.VotingDataBase
	RedisStore *r.VoteStore
	PollClient pb_poll.PollServiceClient
	AuthClient pb_auth.AuthServiceClient
	Config     *config.Config
}

func (v *VotingService) CountVote(ctx context.Context, req *pb.CountVoteRequest) (*pb.CountVoteResponse, error) {
	if req.PollID == "" {
		return &pb.CountVoteResponse{}, status.Error(codes.InvalidArgument, "id cannot be empty")
	}

	v.mu.Lock()
	defer v.mu.Unlock()
	auth_response, err := v.accessTokenValidate(ctx, req.Access)
	if err != nil {
		return &pb.CountVoteResponse{}, err
	}

	hasVoted, err := v.RedisStore.HasVoted(ctx, req.PollID, auth_response.UserId)
	if err != nil {
		logger := ctx.Value(logger_key).(*zap.Logger)
		logger.Warn("Redis check failed, continuing anyway",
			zap.String("poll_id", req.PollID),
			zap.String("user_id", auth_response.UserId),
			zap.Error(err))
	} else if hasVoted {
		return &pb.CountVoteResponse{}, status.Error(
			codes.FailedPrecondition,
			"user already voted in this poll",
		)
	}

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
	recorded, err := v.RedisStore.RecordVote(ctx, req.PollID, auth_response.UserId, ttl)
	if err != nil {
		logger := ctx.Value(logger_key).(*zap.Logger)
		logger.Error("Failed to record vote in Redis",
			zap.String("poll_id", req.PollID),
			zap.String("user_id", auth_response.UserId),
			zap.Error(err))
	} else if !recorded {
		logger := ctx.Value(logger_key).(*zap.Logger)
		logger.Warn("Vote already recorded in Redis (race condition?)",
			zap.String("poll_id", req.PollID),
			zap.String("user_id", auth_response.UserId))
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
	/*auth_response*/ _, err := v.accessTokenValidate(ctx, req.Access)

	if err != nil {
		return &pb.GetVoteResponse{}, err
	}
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
	_, err := v.accessTokenValidate(ctx, req.Access)
	if err != nil {
		return &pb.GetListVotesResponse{}, err
	}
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
}

func (v *VotingService) accessTokenValidate(ctx context.Context, access string) (*pb_auth.ValidateResponse, error) {
	auth_response, err := v.AuthClient.Validate(ctx, &pb_auth.ValidateRequest{Access: access})
	if err != nil {
		return &pb_auth.ValidateResponse{}, status.Error(codes.InvalidArgument, err.Error())
	}
	if !auth_response.Valid {
		return &pb_auth.ValidateResponse{}, status.Error(codes.InvalidArgument, "access token is not valid")
	}
	return auth_response, nil
}
