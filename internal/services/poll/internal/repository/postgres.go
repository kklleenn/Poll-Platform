package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	pb "gitlab.crja72.ru/16-go/poll-platform/internal/proto/poll"
)

type PollDataBase struct {
	DB *sql.DB
}

func (r *PollDataBase) CreateTable(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS polls (
		id VARCHAR(255) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT NOT NULL,
		questions JSONB NOT NULL,
		public_status BOOLEAN NOT NULL
	);
	`
	_, err := r.DB.ExecContext(ctx, query)
	if err != nil {
		return err
	}
	return nil
}

func (r *PollDataBase) DeleteTable(ctx context.Context) error {
	query := `
	DROP TABLE IF EXISTS polls;
	`
	_, err := r.DB.Exec(query)
	if err != nil {
		return err
	}
	return nil
}

func (r *PollDataBase) CreatePoll(ctx context.Context, name string, description string, questions []*pb.Question, public_status bool) (string, error) {
	query := `
        INSERT INTO polls (id, name, description, questions, public_status)
        VALUES ($1, $2, $3, $4, $5)
    `
	id := uuid.New().String()
	json_questions, err := json.Marshal(questions)
	if err != nil {
		return "", err
	}
	_, err = r.DB.ExecContext(ctx, query,
		id, name, description, json_questions, public_status)
	if err != nil {
		return "", err
	}
	return id, err
}

func (r *PollDataBase) GetPoll(ctx context.Context, id string) (*pb.Poll, error) {
	query := `
        SELECT id, name, description, questions, public_status
        FROM polls WHERE id = $1
    `

	poll := &pb.Poll{}
	var questionsJSON []byte

	err := r.DB.QueryRowContext(ctx, query, id).Scan(
		&poll.ID, &poll.Name, &poll.Description, &questionsJSON, &poll.PublicStatus,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(questionsJSON, &poll.Questions)
	if err != nil {
		return nil, err
	}

	return poll, nil
}

func (r *PollDataBase) UpdatePoll(ctx context.Context, id string, name string, description string, questions []*pb.Question, public_status bool) (*pb.Poll, error) {
	query := `
		UPDATE polls 
    	SET name = $1, description = $2, questions = $3, public_status = $4
		WHERE id = $5
		RETURNING id, name, description, questions, public_status
    `
	poll := &pb.Poll{}
	var questionsJSON []byte

	json_questions, err := json.Marshal(questions)
	if err != nil {
		return nil, err
	}

	err = r.DB.QueryRowContext(ctx, query, name, description, json_questions, public_status, id).Scan(
		&poll.ID, &poll.Name, &poll.Description, &questionsJSON, &poll.PublicStatus,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(questionsJSON, &poll.Questions)
	if err != nil {
		return nil, err
	}

	return poll, nil
}

func (r *PollDataBase) DeletePoll(ctx context.Context, id string) (bool, error) {
	query := `DELETE FROM polls WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *PollDataBase) ListPublicPolls(ctx context.Context) ([]*pb.Poll, error) {
	query := `
        SELECT id, name, description, questions, public_status
        FROM polls WHERE public_status = $1
    `
	public_status := true
	rows, err := r.DB.QueryContext(ctx, query, public_status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var polls []*pb.Poll
	for rows.Next() {
		var poll pb.Poll
		var questionsJSON []byte
		err := rows.Scan(
			&poll.ID,
			&poll.Name,
			&poll.Description,
			&questionsJSON,
			&poll.PublicStatus,
		)
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(questionsJSON, &poll.Questions)
		if err != nil {
			return nil, err
		}

		polls = append(polls, &poll)
	}

	return polls, nil
}
