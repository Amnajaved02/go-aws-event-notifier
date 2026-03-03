package notifier

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/sns"
)

type SNSNotifier struct {
	client   *sns.Client
	topicArn string
}

func NewSNSNotifier(client *sns.Client, topicArn string) *SNSNotifier {
	return &SNSNotifier{
		client:   client,
		topicArn: topicArn,
	}
}

func (n *SNSNotifier) Send(ctx context.Context, message string) error {
	_, err := n.client.Publish(ctx, &sns.PublishInput{
		TopicArn: &n.topicArn,
		Message:  &message,
	})
	return err
}