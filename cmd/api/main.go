package main

import (
	"fmt"

	awsclient "github.com/Amnajaved02/go-aws-notifier/internal/aws"
	handler "github.com/Amnajaved02/go-aws-notifier/internal/handlers"
	"github.com/Amnajaved02/go-aws-notifier/internal/repository"
	"github.com/Amnajaved02/go-aws-notifier/internal/service"
	"github.com/gin-gonic/gin"
)

func main(){
	fmt.Println("Incident notifier started!")

	// // create a dummy event
	// event := models.Event{
	// 	Metric: "error_rate",
	// 	Value: 10.1,
	// }

	// // create a dummy rule
	// rule := models.Rule{
	// 	ID: "1",
	// 	Metric: "error_rate",
	// 	Operator: ">",
	// 	Threshold: 5.5,
	// }

	// repo := repository.NewInMemoryRuleRepository()
	// ruleService := service.NewRuleService(repo)

	// _ = ruleService.CreateRule(rule)

	// triggeredRules, _ := ruleService.ProcessEvent(event)

	// for _, r := range triggeredRules {
	// 	fmt.Println("🚨 ALERT TRIGGERED for rule:", r.ID)
	// }

	 r := gin.Default()

    // Initialize repository
    //repo := repository.NewInMemoryRuleRepository()
	
	dynamoClient, _ := awsclient.NewDynamoClient()
	repo := repository.NewDynamoRuleRepository(dynamoClient, "event-rules")

    // Initialize service
    ruleService := service.NewRuleService(repo)

    // Initialize handlers
    ruleHandler := handler.NewRuleHandler(ruleService)
    //eventHandler := handler.NewEventHandler(ruleService)

	sqsClient, err := awsclient.NewSQSClient("some-queue")
	if err != nil {
		panic(err)
	}

	eventHandler := handler.NewEventHandler(sqsClient)

    api := r.Group("/api/v1")
    {
        api.POST("/rules", ruleHandler.CreateRule)
        api.GET("/rules", ruleHandler.GetRules)
        api.POST("/events", eventHandler.EnqueueEvent)
    }

    r.Run(":8080")
}