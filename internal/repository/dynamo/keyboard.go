package dynamo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

var (
	errEmptyKeyboardImageID     = errors.New("image id must not be empty")
	errDuplicateKeyboardImageID = errors.New("image id already exists for this keyboard")
)

// KeyboardRepository is the DynamoDB-backed repository.KeyboardRepository.
type KeyboardRepository struct {
	client    dynamoAPI
	tableName string
}

var _ repository.KeyboardRepository = (*KeyboardRepository)(nil)

// NewKeyboardRepository returns a KeyboardRepository backed by client.
func NewKeyboardRepository(client *dynamodb.Client, tableName string) *KeyboardRepository {
	return &KeyboardRepository{client: client, tableName: tableName}
}

// List implements repository.KeyboardRepository.
func (r *KeyboardRepository) List(
	ctx context.Context,
	ownerID string,
	visibilities []repository.Visibility,
	limit int,
	cursor string,
) ([]repository.Keyboard, string, error) {
	// The expression builder panics on an empty IN(...).
	if len(visibilities) == 0 {
		return []repository.Keyboard{}, "", nil
	}

	startKey, _, err := decodeOwnerCursor(cursor, ownerID)
	if err != nil {
		return nil, "", err
	}

	visValues := make([]expression.OperandBuilder, len(visibilities))
	for i, v := range visibilities {
		visValues[i] = expression.Value(v)
	}

	builder := expression.NewBuilder().
		WithKeyCondition(expression.Key("user_id").Equal(expression.Value(ownerID))).
		WithFilter(expression.Name("visibility").In(visValues[0], visValues[1:]...))

	expr, err := builder.Build()
	if err != nil {
		return nil, "", fmt.Errorf("building keyboard list expression: %w", err)
	}

	items, lastKey, err := queryFullPage(ctx, r.client, &dynamodb.QueryInput{
		TableName:                 &r.tableName,
		KeyConditionExpression:    expr.KeyCondition(),
		FilterExpression:          expr.Filter(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
		ExclusiveStartKey:         startKey,
	}, limit)
	if err != nil {
		return nil, "", fmt.Errorf("querying keyboards for owner %q: %w", ownerID, err)
	}

	keyboards := []repository.Keyboard{}
	if err := attributevalue.UnmarshalListOfMaps(items, &keyboards); err != nil {
		return nil, "", fmt.Errorf("unmarshalling keyboards for owner %q: %w", ownerID, err)
	}

	nextCursor, err := encodeCursor(lastKey, "", "")
	if err != nil {
		return nil, "", fmt.Errorf("encoding next cursor: %w", err)
	}

	return keyboards, nextCursor, nil
}

// Get implements repository.KeyboardRepository.
func (r *KeyboardRepository) Get(ctx context.Context, ownerID, id string) (*repository.Keyboard, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"user_id": &types.AttributeValueMemberS{Value: ownerID},
			"id":      &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("getting keyboard %q for owner %q: %w", id, ownerID, err)
	}

	if len(out.Item) == 0 {
		return nil, repository.ErrNotFound
	}

	var kb repository.Keyboard
	if err := attributevalue.UnmarshalMap(out.Item, &kb); err != nil {
		return nil, fmt.Errorf("unmarshalling keyboard %q for owner %q: %w", id, ownerID, err)
	}

	return &kb, nil
}

// Create implements repository.KeyboardRepository.
func (r *KeyboardRepository) Create(ctx context.Context, kb repository.Keyboard) (*repository.Keyboard, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return nil, fmt.Errorf("creating keyboard %q: %w", kb.ID, repository.ErrNoUserID)
	}
	kb.UserID = ownerID

	item, err := attributevalue.MarshalMap(kb)
	if err != nil {
		return nil, fmt.Errorf("marshalling keyboard %q for owner %q: %w", kb.ID, kb.UserID, err)
	}
	// DynamoDB can't set <map>.<id> unless the map exists.
	for _, attr := range []string{"images", platesAttr, pcbsAttr} {
		if _, ok := item[attr]; !ok {
			item[attr] = &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{}}
		}
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           &r.tableName,
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(id)"),
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return nil, repository.ErrAlreadyExists
		}
		return nil, fmt.Errorf("creating keyboard %q for owner %q: %w", kb.ID, kb.UserID, err)
	}

	return &kb, nil
}

func keyboardKey(ownerID, keyboardID string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"user_id": &types.AttributeValueMemberS{Value: ownerID},
		"id":      &types.AttributeValueMemberS{Value: keyboardID},
	}
}

// Update implements repository.KeyboardRepository.
func (r *KeyboardRepository) Update(ctx context.Context, kb repository.Keyboard) (*repository.Keyboard, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return nil, fmt.Errorf("updating keyboard %q: %w", kb.ID, repository.ErrNoUserID)
	}

	update := expression.
		Set(expression.Name("brand"), expression.Value(kb.Brand)).
		Set(expression.Name("name"), expression.Value(kb.Name)).
		Set(expression.Name("design"), expression.Value(kb.Design)).
		Set(expression.Name("purchase"), expression.Value(kb.Purchase)).
		Set(expression.Name("visibility"), expression.Value(kb.Visibility))
	update = setOrRemovePtr(update, "size", kb.Size)
	update = setOrRemovePtr(update, "layout", kb.Layout)
	update = setOrRemovePtr(update, "notes", kb.Notes)

	expr, err := expression.NewBuilder().
		WithUpdate(update).
		WithCondition(expression.AttributeExists(expression.Name("id"))).
		Build()
	if err != nil {
		return nil, fmt.Errorf("building keyboard update expression for keyboard %q: %w", kb.ID, err)
	}

	out, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       keyboardKey(ownerID, kb.ID),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
		ReturnValues:              types.ReturnValueAllNew,
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("updating keyboard %q for owner %q: %w", kb.ID, ownerID, err)
	}

	var updated repository.Keyboard
	if err := attributevalue.UnmarshalMap(out.Attributes, &updated); err != nil {
		return nil, fmt.Errorf("unmarshalling updated keyboard %q for owner %q: %w", kb.ID, ownerID, err)
	}

	return &updated, nil
}

// Delete implements repository.KeyboardRepository.
func (r *KeyboardRepository) Delete(ctx context.Context, id string) error {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return fmt.Errorf("deleting keyboard %q: %w", id, repository.ErrNoUserID)
	}

	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: &r.tableName,
		Key:       keyboardKey(ownerID, id),
	})
	if err != nil {
		return fmt.Errorf("deleting keyboard %q for owner %q: %w", id, ownerID, err)
	}

	return nil
}

// DeleteAll implements repository.KeyboardRepository.
func (r *KeyboardRepository) DeleteAll(ctx context.Context) error {
	return deleteOwnerItems(ctx, r.client, r.tableName)
}

// AddImage implements repository.KeyboardRepository.
func (r *KeyboardRepository) AddImage(ctx context.Context, keyboardID string, image repository.KeyboardImage) error {
	if image.ImageID == "" {
		return fmt.Errorf("adding image to keyboard %q: %w", keyboardID, errEmptyKeyboardImageID)
	}

	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return fmt.Errorf("adding image to keyboard %q: %w", keyboardID, repository.ErrNoUserID)
	}

	imagePath, ok := mapKey("images", image.ImageID)
	if !ok {
		return fmt.Errorf("adding image %q to keyboard: %w", image.ImageID, errInvalidMapKey)
	}
	entry := repository.KeyboardImageEntry{Path: image.Path, Seq: int(time.Now().UnixNano()), Status: repository.ImageStatusPending}
	update := expression.Set(imagePath, expression.Value(entry))
	cond := expression.AttributeExists(expression.Name("id")).
		And(expression.AttributeNotExists(imagePath)).
		And(expression.Size(expression.Name("images")).LessThan(expression.Value(repository.MaxImagesPerItem)))

	expr, err := expression.NewBuilder().WithUpdate(update).WithCondition(cond).Build()
	if err != nil {
		return fmt.Errorf("building add-image expression for keyboard %q: %w", keyboardID, err)
	}

	_, err = r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       keyboardKey(ownerID, keyboardID),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
		// The failed check hands back the item it was evaluated against, so
		// classifying the failure can't race a concurrent write.
		ReturnValuesOnConditionCheckFailure: types.ReturnValuesOnConditionCheckFailureAllOld,
	})
	if err != nil {
		if ccf, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			if len(ccf.Item) == 0 {
				return repository.ErrNotFound
			}
			if images, ok := ccf.Item["images"].(*types.AttributeValueMemberM); ok && len(images.Value) >= repository.MaxImagesPerItem {
				return fmt.Errorf("adding image %q to keyboard %q: %w", image.ImageID, keyboardID, repository.ErrImageLimitReached)
			}
			return fmt.Errorf("adding image %q to keyboard %q: %w", image.ImageID, keyboardID, errDuplicateKeyboardImageID)
		}
		return fmt.Errorf("adding image %q to keyboard %q owner %q: %w", image.ImageID, keyboardID, ownerID, err)
	}

	return nil
}

func (r *KeyboardRepository) keyboardExists(ctx context.Context, ownerID, id string) (bool, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      &r.tableName,
		Key:            keyboardKey(ownerID, id),
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return false, err
	}
	return len(out.Item) > 0, nil
}

// DeleteImage implements repository.KeyboardRepository.
func (r *KeyboardRepository) DeleteImage(ctx context.Context, keyboardID, imageID string) (*repository.KeyboardImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return nil, fmt.Errorf("deleting image from keyboard %q: %w", keyboardID, repository.ErrNoUserID)
	}

	imagePath, ok := mapKey("images", imageID)
	if !ok {
		return nil, nil //nolint:nilnil // no stored image can have this id, so it's already absent
	}
	expr, err := expression.NewBuilder().
		WithUpdate(expression.Remove(imagePath)).
		WithCondition(
			expression.AttributeExists(expression.Name("id")).
				And(expression.AttributeExists(imagePath)),
		).
		Build()
	if err != nil {
		return nil, fmt.Errorf("building delete-image expression for keyboard %q: %w", keyboardID, err)
	}

	out, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       keyboardKey(ownerID, keyboardID),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
		ReturnValues:              types.ReturnValueAllOld,
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return r.classifyDeleteImageConflict(ctx, ownerID, keyboardID)
		}
		return nil, fmt.Errorf("deleting image %q from keyboard %q owner %q: %w", imageID, keyboardID, ownerID, err)
	}

	var old repository.Keyboard
	if err := attributevalue.UnmarshalMap(out.Attributes, &old); err != nil {
		return nil, fmt.Errorf("unmarshalling pre-delete keyboard %q for owner %q: %w", keyboardID, ownerID, err)
	}
	entry, ok := old.Images[imageID]
	if !ok {
		return nil, nil //nolint:nilnil // no such image already absent is a valid, expected result
	}
	return &entry.Path, nil
}

func (r *KeyboardRepository) classifyDeleteImageConflict(ctx context.Context, ownerID, keyboardID string) (*repository.KeyboardImageKey, error) {
	exists, err := r.keyboardExists(ctx, ownerID, keyboardID)
	if err != nil {
		return nil, fmt.Errorf("classifying delete-image conflict for keyboard %q: %w", keyboardID, err)
	}
	if !exists {
		return nil, repository.ErrNotFound
	}
	return nil, nil //nolint:nilnil // no such image already absent is a valid, expected result
}

// ReorderImages implements repository.KeyboardRepository.
func (r *KeyboardRepository) ReorderImages(ctx context.Context, keyboardID string, imageIDs []string) error {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return fmt.Errorf("reordering images of keyboard %q: %w", keyboardID, repository.ErrNoUserID)
	}

	if err := reorderImages(ctx, r.client, r.tableName, keyboardKey(ownerID, keyboardID), imageIDs); err != nil {
		return fmt.Errorf("reordering images of keyboard %q owner %q: %w", keyboardID, ownerID, err)
	}
	return nil
}

// SetImageStatus implements repository.KeyboardRepository.
func (r *KeyboardRepository) SetImageStatus(ctx context.Context, ownerID, keyboardID, imageID string, forPath repository.KeyboardImageKey, from, to repository.ImageStatus, reason *string) (bool, error) {
	imagePath, ok := mapKey("images", imageID)
	if !ok {
		return false, nil
	}
	update := statusUpdate(field(imagePath, "status"), field(imagePath, "rejection_reason"), to, reason)
	cond := expression.AttributeExists(imagePath).
		And(field(imagePath, "path").Equal(expression.Value(forPath))).
		And(statusIs(field(imagePath, "status"), from))

	expr, err := expression.NewBuilder().WithUpdate(update).WithCondition(cond).Build()
	if err != nil {
		return false, fmt.Errorf("building image status update for keyboard %q: %w", keyboardID, err)
	}

	_, err = r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       keyboardKey(ownerID, keyboardID),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return false, nil
		}
		return false, fmt.Errorf("setting image %q status for keyboard %q owner %q: %w", imageID, keyboardID, ownerID, err)
	}

	return true, nil
}
