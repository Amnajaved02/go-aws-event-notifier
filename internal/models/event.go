package models

type Event struct {
	Metric string `dynamodbav:"metric"`
	Value  float64 `dynamodbav:"value"`
}
