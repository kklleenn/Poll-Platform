package repository

import (
	"context"
	"database/sql"

	"gitlab.crja72.ru/16-go/poll-platform/internal/services/results/internal/domain/entity"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateTable(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS results (
			id SERIAL PRIMARY KEY,
			poll_id VARCHAR(36) NOT NULL,
			question_id VARCHAR(36) NOT NULL,
			answer_id VARCHAR(36) NOT NULL,
			answer_text VARCHAR(500),
			count INT NOT NULL DEFAULT 1,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(poll_id, question_id, answer_id)
		)
	`
	_, err := r.db.ExecContext(ctx, query)
	return err
}

func (r *PostgresRepository) SaveResult(ctx context.Context, result *entity.Result) error {
	query := `
		INSERT INTO results (poll_id, question_id, answer_id, answer_text, count)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (poll_id, question_id, answer_id) DO UPDATE
		SET count = results.count + $5, updated_at = NOW()
	`
	_, err := r.db.ExecContext(ctx, query,
		result.PollID, result.QuestionID, result.AnswerID, result.AnswerText, result.Count)
	return err
}

func (r *PostgresRepository) GetResultsByPoll(ctx context.Context, pollID string) ([]entity.Result, error) {
	query := `
		SELECT poll_id, question_id, answer_id, answer_text, count, created_at, updated_at
		FROM results
		WHERE poll_id = $1
		ORDER BY question_id, count DESC
	`
	rows, err := r.db.QueryContext(ctx, query, pollID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []entity.Result
	for rows.Next() {
		var res entity.Result
		if err := rows.Scan(&res.PollID, &res.QuestionID, &res.AnswerID, &res.AnswerText, &res.Count, &res.CreatedAt, &res.UpdatedAt); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, rows.Err()
}
