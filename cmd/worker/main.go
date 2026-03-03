package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	awsclient "github.com/Amnajaved02/go-aws-notifier/internal/aws"
	"github.com/Amnajaved02/go-aws-notifier/internal/models"
	"github.com/Amnajaved02/go-aws-notifier/internal/notifier"
	"github.com/Amnajaved02/go-aws-notifier/internal/repository"
	"github.com/Amnajaved02/go-aws-notifier/internal/service"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sns"
)


func main() {

	sqsClient, err := awsclient.NewSQSClient("queue-url")
	if err != nil {
		panic(err)
	}


	for {
		output, err := sqsClient.ReceiveMessage()
		if err != nil {
			log.Println("error receiving message:", err)
			continue
		}

		for _, msg := range output.Messages {
			var event models.Event
			err := json.Unmarshal([]byte(*msg.Body), &event)
			if err != nil {
				log.Println("invalid message:", err)
				continue
			}

			fmt.Println("Received event:", event)

			// 🔥 Your processing logic here
			processEvent(event)

			fmt.Println("Deleting event:", event)
			sqsClient.DeleteMessage(msg.ReceiptHandle)
			
		}

		time.Sleep(2 * time.Second)
	}
}


func processEvent(e models.Event) {
	fmt.Println("Processing metric:", e.Metric, "Value:", e.Value)
	//repo := repository.NewInMemoryRuleRepository()
	dynamoClient, _ := awsclient.NewDynamoClient()
	repo := repository.NewDynamoRuleRepository(dynamoClient, "event-rules")

	ruleService := service.NewRuleService(repo)
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion("ap-south-1"))
	if err != nil {
		log.Fatal(err)
	}

	snsClient := sns.NewFromConfig(cfg)

	topicArn := "topic-arn"

	snsNotifier := notifier.NewSNSNotifier(snsClient, topicArn)
	fmt.Printf("Notifier %+v", snsNotifier)

	_, _ = ruleService.ProcessEvent(context.TODO(), e, snsNotifier)
}


