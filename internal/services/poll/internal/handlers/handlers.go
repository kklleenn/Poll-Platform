package handlers

import (
	"context"
	"sync"

	pb_auth "gitlab.crja72.ru/16-go/poll-platform/internal/proto/auth"
	pb "gitlab.crja72.ru/16-go/poll-platform/internal/proto/poll"
	config "gitlab.crja72.ru/16-go/poll-platform/internal/services/poll/internal/config"
	r "gitlab.crja72.ru/16-go/poll-platform/internal/services/poll/internal/repository"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	logger_key = "poll_logger"
)

type PollService struct {
	pb.PollServiceServer
	mu         sync.Mutex
	DB         *r.PollDataBase
	AuthClient pb_auth.AuthServiceClient
	Config     *config.Config
}

func (p *PollService) CreatePoll(ctx context.Context, req *pb.CreatePollRequest) (*pb.CreatePollResponse, error) {
	if req.Name == "" {
		return &pb.CreatePollResponse{}, status.Error(codes.InvalidArgument, "poll cannot be unnamed")
	}

	if req.Description == "" {
		return &pb.CreatePollResponse{}, status.Error(codes.InvalidArgument, "description cannot be empty")
	}
	p.mu.Lock()
	/*auth_response*/ _, err := p.accessTokenValidate(ctx, req.Access)
	if err != nil {
		return &pb.CreatePollResponse{}, err
	}

	id, err := p.DB.CreatePoll(ctx, req.Name, req.Description, req.Questions, req.PublicStatus)
	if err != nil {
		return &pb.CreatePollResponse{}, status.Error(codes.Internal, err.Error())
	}

	p.mu.Unlock()

	return &pb.CreatePollResponse{ID: id}, nil
}

func (p *PollService) GetPoll(ctx context.Context, req *pb.GetPollRequest) (*pb.GetPollResponse, error) {
	if req.ID == "" {
		return &pb.GetPollResponse{}, status.Error(codes.InvalidArgument, "id cannot be empty")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	poll, err := p.DB.GetPoll(ctx, req.ID)
	if err != nil {
		return &pb.GetPollResponse{}, status.Error(codes.NotFound, err.Error())
	}
	if !poll.PublicStatus {
		/*auth_response*/ _, err = p.accessTokenValidate(ctx, req.Access)
		if err != nil {
			return &pb.GetPollResponse{}, err
		} else {
			return &pb.GetPollResponse{Poll: poll}, nil
		}
	} else {
		return &pb.GetPollResponse{Poll: poll}, nil
	}
}

func (p *PollService) UpdatePoll(ctx context.Context, req *pb.UpdatePollRequest) (*pb.UpdatePollResponse, error) {
	if req.Name == "" {
		return &pb.UpdatePollResponse{}, status.Error(codes.InvalidArgument, "poll cannot be unnamed")
	}
	if req.Description == "" {
		return &pb.UpdatePollResponse{}, status.Error(codes.InvalidArgument, "description cannot be empty")
	}
	if req.ID == "" {
		return &pb.UpdatePollResponse{}, status.Error(codes.InvalidArgument, "id cannot be empty")
	}
	/*auth_response*/ _, err := p.accessTokenValidate(ctx, req.Access)
	if err != nil {
		return &pb.UpdatePollResponse{}, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	poll, err := p.DB.UpdatePoll(ctx, req.ID, req.Name, req.Description, req.Questions, req.PublicStatus)
	if err != nil {
		return &pb.UpdatePollResponse{}, status.Error(codes.NotFound, err.Error())
	} else {
		return &pb.UpdatePollResponse{Poll: poll}, nil
	}
}

func (p *PollService) DeletePoll(ctx context.Context, req *pb.DeletePollRequest) (*pb.DeletePollResponse, error) {
	if req.ID == "" {
		return &pb.DeletePollResponse{}, status.Error(codes.InvalidArgument, "id cannot be empty")
	}
	/*auth_response*/ _, err := p.accessTokenValidate(ctx, req.Access)
	if err != nil {
		return &pb.DeletePollResponse{}, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	ok, err := p.DB.DeletePoll(ctx, req.ID)
	return &pb.DeletePollResponse{Success: ok}, err

}

func (p *PollService) ListPublicPolls(ctx context.Context, req *pb.ListPublicPollsRequest) (*pb.ListPublicPollsResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	polls := make([]*pb.Poll, 0)
	list_polls, err := p.DB.ListPublicPolls(ctx)
	if err != nil {
		return &pb.ListPublicPollsResponse{}, err
	}
	for _, poll := range list_polls {
		polls = append(polls, &pb.Poll{ID: poll.ID, Name: poll.Name, Description: poll.Description, Questions: poll.Questions, PublicStatus: poll.PublicStatus})
	}
	return &pb.ListPublicPollsResponse{Polls: polls}, nil

}

func (p *PollService) RegistLoggerInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		ctx = WithLogger(ctx, logger)
		return handler(ctx, req)
	}
}

func (p *PollService) LoggingInterceptor() grpc.UnaryServerInterceptor {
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

func (p *PollService) accessTokenValidate(ctx context.Context, access string) (*pb_auth.ValidateResponse, error) {
	auth_response, err := p.AuthClient.Validate(ctx, &pb_auth.ValidateRequest{Access: access})
	if err != nil {
		return &pb_auth.ValidateResponse{}, status.Error(codes.InvalidArgument, err.Error())
	}
	if !auth_response.Valid {
		return &pb_auth.ValidateResponse{}, status.Error(codes.InvalidArgument, "access token is not valid")
	}
	return auth_response, nil
}

/*
Добавить ошибку при ненахождении опроса по id
В интерсепторы можно будет добавить некоторые паттерны отказоустойчивости (retry, timeout)
*/
