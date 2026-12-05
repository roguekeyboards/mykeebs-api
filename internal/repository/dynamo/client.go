package dynamo

import (
	"context"
	"math"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// queryLimit clamps limit to [1, math.MaxInt32]. The early returns let
// gosec prove the int32 conversion is in range.
func queryLimit(limit int) *int32 {
	if limit < 1 {
		return aws.Int32(1)
	}
	if limit > math.MaxInt32 {
		return aws.Int32(math.MaxInt32)
	}
	return aws.Int32(int32(limit))
}

// queryReadSize is each Query's read size: the largest page a client can
// ask for.
const queryReadSize = 100

// queryFullPage repeats in until it has limit matches or the key range runs
// out, since DynamoDB applies Limit before the filter.
func queryFullPage(ctx context.Context, client dynamoAPI, in *dynamodb.QueryInput, limit int) ([]map[string]types.AttributeValue, map[string]types.AttributeValue, error) {
	in.Limit = aws.Int32(queryReadSize)
	want := int(*queryLimit(limit))

	var items []map[string]types.AttributeValue
	for {
		out, err := client.Query(ctx, in)
		if err != nil {
			return nil, nil, err
		}

		if len(items)+len(out.Items) > want {
			items = append(items, out.Items[:want-len(items)]...)
			last := items[len(items)-1]
			return items, map[string]types.AttributeValue{"user_id": last["user_id"], "id": last["id"]}, nil
		}

		items = append(items, out.Items...)
		if len(items) == want || len(out.LastEvaluatedKey) == 0 {
			return items, out.LastEvaluatedKey, nil
		}
		in.ExclusiveStartKey = out.LastEvaluatedKey
	}
}

// dynamoAPI is the subset of *dynamodb.Client this package uses.
type dynamoAPI interface {
	Query(ctx context.Context, params *dynamodb.QueryInput, optFns ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error)
	GetItem(ctx context.Context, params *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
	PutItem(ctx context.Context, params *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
	UpdateItem(ctx context.Context, params *dynamodb.UpdateItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error)
	DeleteItem(ctx context.Context, params *dynamodb.DeleteItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error)
	TransactWriteItems(ctx context.Context, params *dynamodb.TransactWriteItemsInput, optFns ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error)
	BatchWriteItem(ctx context.Context, params *dynamodb.BatchWriteItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.BatchWriteItemOutput, error)
}
