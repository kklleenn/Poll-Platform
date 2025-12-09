package repository

import (
	"context"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/results/internal/domain/entity"
)

type ResultsRepository interface {
	SaveResult(ctx context.Context, result *entity.Result) error
	GetResultsByPoll(ctx context.Context, pollID string) ([]entity.Result, error)
	CreateTable(ctx context.Context) error
}
