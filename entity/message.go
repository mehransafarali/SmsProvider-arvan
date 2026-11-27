package entity

import "time"

type MessagePriority string

const (
	MessagePriorityNormal  MessagePriority = "normal"
	MessagePriorityExpress MessagePriority = "express"
)

type NewMessage struct {
	UserID        string
	Sender        string
	Recipient     string
	Body          string
	Priority      MessagePriority
	SLADeadlineAt *time.Time
}
