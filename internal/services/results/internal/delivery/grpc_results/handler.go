package grpc

import (
	"context"

	pb "gitlab.crja72.ru/16-go/poll-platform/internal/proto/results"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/results/internal/domain/entity"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/results/internal/domain/usecase"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

const (
	logger_key = "results_logger"
)

type ResultsHandler struct {
	pb.UnimplementedResultsServiceServer
	resultsUC usecase.ResultsUseCase
}

func NewResultsHandler(resultsUC usecase.ResultsUseCase) *ResultsHandler {
	return &ResultsHandler{
		resultsUC: resultsUC,
	}
}

func (h *ResultsHandler) SummarizeResults(ctx context.Context, req *pb.SummarizeResultsRequest) (*pb.SummarizeResultsResponse, error) {
	summary, err := h.resultsUC.SummarizeResults(ctx, req.ID, req.AccessToken)
	if err != nil {
		return nil, err
	}

	protoSummary := &pb.PollSummary{
		ID:         summary.PollID,
		Name:       summary.PollName,
		TotalVotes: int32(summary.TotalVotes),
		Questions:  h.mapQuestionResults(summary.QuestionResults),
	}

	return &pb.SummarizeResultsResponse{
		Summary: protoSummary,
	}, nil
}

func (h *ResultsHandler) mapQuestionResults(questionResults []entity.QuestionResult) []*pb.QuestionResult {
	protoQuestions := make([]*pb.QuestionResult, len(questionResults))

	for i, qr := range questionResults {
		protoQuestions[i] = &pb.QuestionResult{
			ID:             qr.QuestionID,
			Question:       qr.QuestionText,
			Type:           h.mapQuestionType(qr.QuestionType),
			TotalResponses: int32(qr.TotalResponses),
			AnswerResults:  h.mapAnswerResults(qr.AnswerResults),
		}
	}

	return protoQuestions
}

func (h *ResultsHandler) mapAnswerResults(answerResults []entity.AnswerResult) []*pb.AnswerResult {
	protoAnswers := make([]*pb.AnswerResult, len(answerResults))

	for i, ar := range answerResults {
		protoAnswers[i] = &pb.AnswerResult{
			AnswerId:   ar.AnswerID,
			AnswerText: ar.AnswerText,
			Count:      int32(ar.Count),
			Percentage: ar.Percentage,
		}
	}

	return protoAnswers
}

func (h *ResultsHandler) mapQuestionType(questionType string) pb.QuestionType {
	switch questionType {
	case "SINGLE":
		return pb.QuestionType_SINGLE
	case "MULTIPLE":
		return pb.QuestionType_MULTIPLE
	case "TEXT":
		return pb.QuestionType_TEXT
	default:
		return pb.QuestionType_SINGLE
	}
}

func (h *ResultsHandler) RegistLoggerInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		ctx = WithLogger(ctx, logger)
		return handler(ctx, req)
	}
}

func (h *ResultsHandler) LoggingInterceptor() grpc.UnaryServerInterceptor {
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
