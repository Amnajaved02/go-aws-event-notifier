package repository

import (
	"context"
	"github.com/Amnajaved02/go-aws-notifier/internal/models"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type DynamoRuleRepository struct{
	client    *dynamodb.Client
	tableName string
}

func NewDynamoRuleRepository(client *dynamodb.Client, table string) *DynamoRuleRepository {
	return &DynamoRuleRepository{
		client:    client,
		tableName: table,
	}
}

func (r *DynamoRuleRepository) Create(rule models.Rule) error {

	item, err := attributevalue.MarshalMap(rule)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(context.TODO(), &dynamodb.PutItemInput{
		TableName: &r.tableName,
		Item:      item,
	})

	return err
}

func (r *DynamoRuleRepository) GetAll() ([]models.Rule, error) {

	out, err := r.client.Scan(context.TODO(), &dynamodb.ScanInput{
		TableName: &r.tableName,
	})

	if err != nil {
		return nil, err
	}

	var rules []models.Rule
	err = attributevalue.UnmarshalListOfMaps(out.Items, &rules)
	if err != nil {
		return nil, err
	}

	return rules, nil
}

func (r *DynamoRuleRepository) GetByMetric(metric string) ([]models.Rule, error) {

	out, err := r.client.Query(context.TODO(), &dynamodb.QueryInput{
		TableName:              &r.tableName,
		KeyConditionExpression: aws.String("metric = :m"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":m": &types.AttributeValueMemberS{Value: metric},
		},
	})

	if err != nil {
		return nil, err
	}

	var rules []models.Rule
	err = attributevalue.UnmarshalListOfMaps(out.Items, &rules)
	if err != nil {
		return nil, err
	}

	return rules, nil
}