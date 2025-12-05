package handlers

import (
	"context"
	"sync"

	pb "gitlab.crja72.ru/16-go/poll-platform/internal/proto/poll"
	config "gitlab.crja72.ru/16-go/poll-platform/internal/services/poll/internal/config"
	r "gitlab.crja72.ru/16-go/poll-platform/internal/services/poll/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PollService struct {
	pb.PollServiceServer
	mu     sync.Mutex
	DB     *r.PollDataBase
	Config *config.Config
}

func (p *PollService) CreatePoll(ctx context.Context, req *pb.CreatePollRequest) (*pb.CreatePollResponse, error) {
	if req.Name == "" {
		return &pb.CreatePollResponse{}, status.Error(codes.InvalidArgument, "///")
	}

	if req.Description == "" {
		return &pb.CreatePollResponse{}, status.Error(codes.InvalidArgument, "///")
	}
	p.mu.Lock()

	// req.Access

	id, err := p.DB.CreatePoll(ctx, req.Name, req.Description, req.Questions, req.PublicStatus)
	if err != nil {
		return &pb.CreatePollResponse{}, status.Error(codes.Internal, err.Error())
	}

	p.mu.Unlock()

	return &pb.CreatePollResponse{ID: id}, nil
}

func (p *PollService) GetPoll(ctx context.Context, req *pb.GetPollRequest) (*pb.GetPollResponse, error) {
	if req.ID == "" {
		return &pb.GetPollResponse{}, status.Error(codes.InvalidArgument, "///")
	}
	// req.Access
	p.mu.Lock()
	defer p.mu.Unlock()
	poll, err := p.DB.GetPoll(ctx, req.ID)
	if err != nil {
		return &pb.GetPollResponse{}, status.Error(codes.NotFound, err.Error())
	} else {
		return &pb.GetPollResponse{Poll: poll}, nil
	}
}

func (p *PollService) UpdatePoll(ctx context.Context, req *pb.UpdatePollRequest) (*pb.UpdatePollResponse, error) {
	if req.Name == "" {
		return &pb.UpdatePollResponse{}, status.Error(codes.InvalidArgument, "///")
	}
	if req.Description == "" {
		return &pb.UpdatePollResponse{}, status.Error(codes.InvalidArgument, "///")
	}
	if req.ID == "" {
		return &pb.UpdatePollResponse{}, status.Error(codes.InvalidArgument, "///")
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
		return &pb.DeletePollResponse{}, status.Error(codes.InvalidArgument, "///")
	}
	// req.Access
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
