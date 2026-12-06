package db

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
)

// DynamoTable reads and writes items directly in one DynamoDB table.
type DynamoTable struct {
	client    *dynamodb.Client
	tableName string
}

// NewDynamoTable returns a DynamoTable for tableName at
// support.DynamoDBEndpointURL().
func NewDynamoTable(ctx context.Context, tableName string) *DynamoTable {
	endpoint := support.DynamoDBEndpointURL()

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		panic(err)
	}

	if endpoint != "" {
		awsCfg.Credentials = credentials.NewStaticCredentialsProvider("test", "test", "")
	}

	client := dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
	})

	return &DynamoTable{client: client, tableName: tableName}
}

// PutItem marshals item with attributevalue and writes it to the table,
// overwriting any existing item at the same key.
func (t *DynamoTable) PutItem(ctx context.Context, item any) error {
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return err
	}

	_, err = t.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: &t.tableName,
		Item:      av,
	})
	return err
}

// DeleteItem deletes the item at key, a map of string key attributes. A
// missing item is not an error.
func (t *DynamoTable) DeleteItem(ctx context.Context, key map[string]string) error {
	avKey := make(map[string]types.AttributeValue, len(key))
	for k, v := range key {
		avKey[k] = &types.AttributeValueMemberS{Value: v}
	}

	_, err := t.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: &t.tableName,
		Key:       avKey,
	})
	return err
}

// GetItem reads the item at key into out. found is false when there's no
// such item.
func (t *DynamoTable) GetItem(ctx context.Context, key map[string]string, out any) (found bool, err error) {
	avKey := make(map[string]types.AttributeValue, len(key))
	for k, v := range key {
		avKey[k] = &types.AttributeValueMemberS{Value: v}
	}

	res, err := t.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      &t.tableName,
		Key:            avKey,
		ConsistentRead: aws.Bool(true),
	})
	if err != nil || res.Item == nil {
		return false, err
	}
	return true, attributevalue.UnmarshalMap(res.Item, out)
}
