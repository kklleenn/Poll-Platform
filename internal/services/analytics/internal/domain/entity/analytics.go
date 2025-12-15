package entity

import "time"

type AnalyticsEvent struct {
	SessionID string
	PollID    string
	UserID    string
	EventType string
	Metadata  map[string]interface{}
	Timestamp time.Time
}

type SessionAnalytics struct {
	SessionID       string
	PollID          string
	UserID          string
	UserAgent       string
	IPAddress       string
	StartedAt       time.Time
	CompletedAt     time.Time
	TotalDuration   int64
	QuestionTimings map[string]int64
	Device          string
	OS              string
	Browser         string
	Country         string
	Region          string
	City            string
}

type PollAnalyticsStats struct {
	PollID              string
	TotalSessions       int64
	CompletedSessions   int64
	AbandonedSessions   int64
	AverageTimePerVote  int64
	DeviceDistribution  map[string]int64
	OSDistribution      map[string]int64
	BrowserDistribution map[string]int64
	GeographicData      map[string]int64
	TimeByQuestion      map[string]int64
	LastUpdated         time.Time
}
