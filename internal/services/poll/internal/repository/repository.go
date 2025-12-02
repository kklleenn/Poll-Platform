package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	pb "gitlab.crja72.ru/16-go/poll-platform/internal/proto/poll"
)

type PollRepository struct {
	db *sql.DB
}

func NewPollRepository(db *sql.DB) *PollRepository {
	return &PollRepository{db: db}
}

func (r *PollRepository) CreatePoll(ctx context.Context, name string, description string, questions []*pb.Question, public_status bool) (string, error) {
	query := `
        INSERT INTO polls (id, name, description, questions, public_status)
        VALUES ($1, $2, $3, $4, $5)
    `
	id := r.generateID()
	_, err := r.db.ExecContext(ctx, query,
		id, name, description, questions, public_status)
	if err != nil {
		return "", err
	}
	return id, err
}

func (r *PollRepository) GetPoll(ctx context.Context, id string) (*pb.Poll, error) {
	query := `
        SELECT id, name, description, questions, public_status
        FROM polls WHERE id = $1
    `

	poll := &pb.Poll{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&poll.ID, &poll.Name, &poll.Description, &poll.Questions, &poll.PublicStatus,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return poll, nil
}

func (r *PollRepository) UpdatePoll(ctx context.Context, id string, name string, description string, questions []*pb.Question, public_status bool) (*pb.Poll, error) {
	query := `
        UPDATE polls 
        SET name = $1, description = $2, questions = $3, public_status = $4, 
        WHERE id = $5
    `
	poll := &pb.Poll{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&poll.ID, &poll.Name, &poll.Description, &poll.Questions, &poll.PublicStatus,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return poll, nil
}

func (r *PollRepository) DeletePoll(ctx context.Context, id string) (bool, error) {
	query := `DELETE FROM polls WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *PollRepository) ListPublicPolls(ctx context.Context) ([]*pb.Poll, error) {
	query := `
        SELECT id, name, description, questions, public_status
        FROM polls WHERE public_status = $1
    `
	public_status := true
	rows, err := r.db.QueryContext(ctx, query, public_status)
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
		err := rows.Scan(
			&poll.ID,
			&poll.Name,
			&poll.Description,
			&poll.Questions,
			&poll.PublicStatus,
		)
		if err != nil {
			return nil, err
		}
		polls = append(polls, &poll)
	}

	return polls, nil
}

func (r *PollRepository) generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
