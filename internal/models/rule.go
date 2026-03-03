package models 

type Rule struct {
	ID			string 	`dynamodbav:"id"`
	Metric 		string 	`dynamodbav:"metric"`
	Operator 	string 	`dynamodbav:"operator"`
	Threshold 	float64 `dynamodbav:"threshold"`
}