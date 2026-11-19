package sqs

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

type Queue struct {
	sqsClient *sqs.Client
	queueUrl  string
}

func NewSQSQueue(sqsClient *sqs.Client, queueUrl string) *Queue {
	return &Queue{sqsClient: sqsClient, queueUrl: queueUrl}
}

func NewSQSClient(ctx context.Context, region string, env string) (*sqs.Client, error) {
	sdkConfig, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
	)
	if err != nil {
		return nil, err
	}
	return sqs.NewFromConfig(sdkConfig, func(o *sqs.Options) {
		if env == "development" || env == "dev" {
			o.BaseEndpoint = aws.String("http://localhost:4566")
		}
	}), nil
}

func (q *Queue) CreateQueue(ctx context.Context, queueName string) error {
	res, err := q.sqsClient.CreateQueue(ctx, &sqs.CreateQueueInput{
		QueueName: aws.String(queueName),
	})
	if err != nil {
		return err
	}
	q.queueUrl = *res.QueueUrl
	return nil
}

/*
Sends a message to the queue.
*/
func (q *Queue) SendMessage(ctx context.Context, message string) error {
	_, err := q.sqsClient.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(q.queueUrl),
		MessageBody: aws.String(message),
	})
	if err != nil {
		return err
	}
	return nil
}

/*
Receives body, receipt handle, error from the queue.
*/
func (q *Queue) ReceiveMessage(ctx context.Context) (string, string, error) {
	msgResult, err := q.sqsClient.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl: &q.queueUrl,
	})
	if err != nil {
		return "", "", err
	}
	if len(msgResult.Messages) == 0 {
		return "", "", nil
	}

	return *msgResult.Messages[0].Body, *msgResult.Messages[0].ReceiptHandle, nil
}

func (q *Queue) DeleteMessage(ctx context.Context, receiptHandle string) error {
	_, err := q.sqsClient.DeleteMessage(ctx, &sqs.DeleteMessageInput{
		QueueUrl:      &q.queueUrl,
		ReceiptHandle: aws.String(receiptHandle),
	})
	return err
}
