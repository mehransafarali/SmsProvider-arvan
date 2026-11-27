package entity

import "time"

type MessagePriority string

const (
	MessagePriorityNormal  MessagePriority = "normal"
	MessagePriorityExpress MessagePriority = "express"
)

type MessageStatus string

const (
	MessageStatusQueued MessageStatus = "queued"
	MessageStatusSent   MessageStatus = "sent"
	MessageStatusFailed MessageStatus = "failed"
)

type NewMessage struct {
	UserID        string
	Sender        string
	Recipient     string
	Body          string
	Priority      MessagePriority
	SLADeadlineAt *time.Time
}

type Message struct {
	ID                 string
	UserID             string
	Sender             string
	Recipient          string
	Body               string
	Priority           MessagePriority
	Status             MessageStatus
	CreatedAt          time.Time
	SLADeadlineAt      *time.Time
	OperatorAcceptedAt *time.Time
}
