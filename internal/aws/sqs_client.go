package awsclient

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

type SQSClient struct{
	client   *sqs.Client
	queueURL string
}

func NewSQSClient(queueURL string) (*SQSClient, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
    config.WithRegion("ap-south-1"), // ← CHANGE THIS
	)
	
	if err != nil {
		return nil, err
	}

	return &SQSClient{
		client:   sqs.NewFromConfig(cfg),
		queueURL: queueURL,
	}, nil
}

func (s *SQSClient) SendMessage(message string) error {
	_, err := s.client.SendMessage(context.TODO(), &sqs.SendMessageInput{
		QueueUrl:    &s.queueURL,
		MessageBody: &message,
	})
	return err
}

func (s *SQSClient) ReceiveMessage() (sqs.ReceiveMessageOutput,error) {
	output, err := s.client.ReceiveMessage(context.TODO(), &sqs.ReceiveMessageInput{
			QueueUrl:            &s.queueURL,
			MaxNumberOfMessages: 1,
			WaitTimeSeconds:     10, // long polling
	})
	return *output, err
}

func (s *SQSClient) DeleteMessage(receiptHandle *string) {
	_, err := s.client.DeleteMessage(context.TODO(), &sqs.DeleteMessageInput{
				QueueUrl:      &s.queueURL,
				ReceiptHandle: receiptHandle,
			})

	if err != nil {
		fmt.Println("failed to delete message:", err)
	}
}
