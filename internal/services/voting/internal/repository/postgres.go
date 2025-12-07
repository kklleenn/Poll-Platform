package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	pb "gitlab.crja72.ru/16-go/poll-platform/internal/proto/voting"
)

type VotingDataBase struct {
	DB *sql.DB
}

/*message Answer {
    string ID = 1;
    repeated string selected_answers = 2;
    string text_answer = 3;
}

message Vote {
    string pollID = 1;
    string ID = 2;
    repeated Answer answers = 3;*/

func (r *VotingDataBase) CreateTable(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS votes (
		id VARCHAR(255) PRIMARY KEY,
		poll_id VARCHAR(255) NOT NULL,
		answers JSONB NOT NULL
	);
	`
	_, err := r.DB.ExecContext(ctx, query)
	if err != nil {
		return err
	}
	return nil
}

func (r *VotingDataBase) DeleteTable(ctx context.Context) error {
	query := `
	DROP TABLE IF EXISTS votes;
	`
	_, err := r.DB.Exec(query)
	if err != nil {
		return err
	}
	return nil
}

func (r *VotingDataBase) CountVote(ctx context.Context, poll_id string, answers []*pb.Answer) (string, error) {
	query := `
        INSERT INTO votes (id, poll_id, answers)
        VALUES ($1, $2, $3)
    `
	id := uuid.New().String()
	json_answers, err := json.Marshal(answers)
	if err != nil {
		return "", err
	}
	_, err = r.DB.ExecContext(ctx, query,
		id, poll_id, json_answers)
	if err != nil {
		return "", err
	}
	return id, err
}

func (r *VotingDataBase) GetVote(ctx context.Context, id string, poll_id string) (*pb.Vote, error) {
	query := `
        SELECT id, poll_id, answers
        FROM votes WHERE id = $1
    `

	vote := &pb.Vote{}
	var answersJSON []byte

	err := r.DB.QueryRowContext(ctx, query, id).Scan(
		&vote.ID, &vote.PollID, &answersJSON,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(answersJSON, &vote.Answers)
	if err != nil {
		return nil, err
	}

	return vote, nil
}

func (r *VotingDataBase) GetListVotes(ctx context.Context, poll_id string) ([]*pb.Vote, error) {
	query := `
        SELECT id, poll_id, answers
        FROM votes WHERE poll_id = $1
    `
	rows, err := r.DB.QueryContext(ctx, query, poll_id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var votes []*pb.Vote
	for rows.Next() {
		var vote pb.Vote
		var answersJSON []byte
		err := rows.Scan(
			&vote.ID, &vote.PollID, &answersJSON,
		)
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(answersJSON, &vote.Answers)
		if err != nil {
			return nil, err
		}

		votes = append(votes, &vote)
	}

	return votes, nil
}
