package dynamo

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// reorderImages numbers the images from 0, so one added later, whose seq is
// a timestamp, still sorts last.
func reorderImages(ctx context.Context, client dynamoAPI, tableName string, key map[string]types.AttributeValue, imageIDs []string) error {
	var update expression.UpdateBuilder
	cond := expression.AttributeExists(expression.Name("id")).
		And(expression.Size(expression.Name("images")).Equal(expression.Value(len(imageIDs))))
	for i, imageID := range imageIDs {
		imagePath, ok := mapKey("images", imageID)
		if !ok {
			return repository.ErrMutationConflict // no stored image can have this id
		}
		update = update.Set(field(imagePath, "seq"), expression.Value(i))
		cond = cond.And(expression.AttributeExists(imagePath))
	}

	expr, err := expression.NewBuilder().WithUpdate(update).WithCondition(cond).Build()
	if err != nil {
		return fmt.Errorf("building expression: %w", err)
	}

	_, err = client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                           &tableName,
		Key:                                 key,
		UpdateExpression:                    expr.Update(),
		ConditionExpression:                 expr.Condition(),
		ExpressionAttributeNames:            expr.Names(),
		ExpressionAttributeValues:           expr.Values(),
		ReturnValuesOnConditionCheckFailure: types.ReturnValuesOnConditionCheckFailureAllOld,
	})
	if ccf, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
		if len(ccf.Item) == 0 {
			return repository.ErrNotFound
		}
		return repository.ErrMutationConflict
	}
	return err
}
