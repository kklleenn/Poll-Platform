package entity

import "time"

type Result struct {
	PollID     string
	QuestionID string
	AnswerID   string
	AnswerText string
	Count      int
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type PollSummary struct {
	PollID          string
	PollName        string
	TotalVotes      int
	QuestionResults []QuestionResult
}

type QuestionResult struct {
	QuestionID     string
	QuestionText   string
	QuestionType   string
	TotalResponses int
	AnswerResults  []AnswerResult
}

type AnswerResult struct {
	AnswerID   string
	AnswerText string
	Count      int
	Percentage float32
}
