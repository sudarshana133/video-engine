package queue

import (
	"context"
)

type Queue interface {
	CreateQueue(ctx context.Context, queueName string) error

	SendMessage(ctx context.Context, message string) error

	ReceiveMessage(ctx context.Context) (string, string, error)

	DeleteMessage(ctx context.Context, message string) error
}
