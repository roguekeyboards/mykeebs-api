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

// errEmptyDeskmatImageID rejects an image with no ImageID.
var errEmptyDeskmatImageID = errors.New("image id must not be empty")

// errDuplicateDeskmatImageID rejects an ImageID already on the deskmat.
var errDuplicateDeskmatImageID = errors.New("image id already exists for this deskmat")

// DeskmatRepository is the DynamoDB-backed repository.DeskmatRepository.
type DeskmatRepository struct {
	client    dynamoAPI
	tableName string
}

var _ repository.DeskmatRepository = (*DeskmatRepository)(nil)

// NewDeskmatRepository returns a DeskmatRepository backed by client.
func NewDeskmatRepository(client *dynamodb.Client, tableName string) *DeskmatRepository {
	return &DeskmatRepository{client: client, tableName: tableName}
}

// List implements repository.DeskmatRepository.
func (r *DeskmatRepository) List(
	ctx context.Context,
	ownerID string,
	visibilities []repository.Visibility,
	limit int,
	cursor string,
) ([]repository.Deskmat, string, error) {
	// No visibility tier is readable, so nothing can match - short-circuit
	// rather than build a Query with an empty IN(...) filter (which the
	// expression builder below would panic constructing).
	if len(visibilities) == 0 {
		return []repository.Deskmat{}, "", nil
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
		return nil, "", fmt.Errorf("building deskmat list expression: %w", err)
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
		return nil, "", fmt.Errorf("querying deskmats for owner %q: %w", ownerID, err)
	}

	deskmats := []repository.Deskmat{}
	if err := attributevalue.UnmarshalListOfMaps(items, &deskmats); err != nil {
		return nil, "", fmt.Errorf("unmarshalling deskmats for owner %q: %w", ownerID, err)
	}

	nextCursor, err := encodeCursor(lastKey, "", "")
	if err != nil {
		return nil, "", fmt.Errorf("encoding next cursor: %w", err)
	}

	return deskmats, nextCursor, nil
}

// Get implements repository.DeskmatRepository.
func (r *DeskmatRepository) Get(ctx context.Context, ownerID, id string) (*repository.Deskmat, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"user_id": &types.AttributeValueMemberS{Value: ownerID},
			"id":      &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("getting deskmat %q for owner %q: %w", id, ownerID, err)
	}

	if len(out.Item) == 0 {
		return nil, repository.ErrNotFound
	}

	var dm repository.Deskmat
	if err := attributevalue.UnmarshalMap(out.Item, &dm); err != nil {
		return nil, fmt.Errorf("unmarshalling deskmat %q for owner %q: %w", id, ownerID, err)
	}

	return &dm, nil
}

// Create implements repository.DeskmatRepository.
func (r *DeskmatRepository) Create(ctx context.Context, dm repository.Deskmat) (*repository.Deskmat, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return nil, fmt.Errorf("creating deskmat %q: %w", dm.ID, repository.ErrNoUserID)
	}
	dm.UserID = ownerID

	item, err := attributevalue.MarshalMap(dm)
	if err != nil {
		return nil, fmt.Errorf("marshalling deskmat %q for owner %q: %w", dm.ID, dm.UserID, err)
	}
	// AddImage addresses images.<id> in place - DynamoDB won't auto-vivify
	// the parent Map, so seed an empty one.
	if _, ok := item["images"]; !ok {
		item["images"] = &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{}}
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
		return nil, fmt.Errorf("creating deskmat %q for owner %q: %w", dm.ID, dm.UserID, err)
	}

	return &dm, nil
}

// deskmatKey builds the base-table primary key for a deskmat.
func deskmatKey(ownerID, deskmatID string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"user_id": &types.AttributeValueMemberS{Value: ownerID},
		"id":      &types.AttributeValueMemberS{Value: deskmatID},
	}
}

// Update rewrites the caller's deskmat from the request body with a single
// UpdateItem. images isn't named, so it carries forward.
// id is the sort key, so a failed attribute_exists(id) can only mean the
// deskmat is gone -> ErrNotFound.
func (r *DeskmatRepository) Update(ctx context.Context, dm repository.Deskmat) (*repository.Deskmat, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return nil, fmt.Errorf("updating deskmat %q: %w", dm.ID, repository.ErrNoUserID)
	}

	update := expression.
		Set(expression.Name("brand"), expression.Value(dm.Brand)).
		Set(expression.Name("name"), expression.Value(dm.Name)).
		Set(expression.Name("purchase"), expression.Value(dm.Purchase)).
		Set(expression.Name("visibility"), expression.Value(dm.Visibility))
	update = setOrRemovePtr(update, "width_mm", dm.WidthMM)
	update = setOrRemovePtr(update, "height_mm", dm.HeightMM)
	update = setOrRemovePtr(update, "thickness_mm", dm.ThicknessMM)
	update = setOrRemovePtr(update, "material", dm.Material)
	update = setOrRemovePtr(update, "stitched_edges", dm.StitchedEdges)
	update = setOrRemovePtr(update, "keycap_set_id", dm.KeycapSetID)
	update = setOrRemovePtr(update, "notes", dm.Notes)

	expr, err := expression.NewBuilder().
		WithUpdate(update).
		WithCondition(expression.AttributeExists(expression.Name("id"))).
		Build()
	if err != nil {
		return nil, fmt.Errorf("building deskmat update expression for deskmat %q: %w", dm.ID, err)
	}

	out, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       deskmatKey(ownerID, dm.ID),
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
		return nil, fmt.Errorf("updating deskmat %q for owner %q: %w", dm.ID, ownerID, err)
	}

	var updated repository.Deskmat
	if err := attributevalue.UnmarshalMap(out.Attributes, &updated); err != nil {
		return nil, fmt.Errorf("unmarshalling updated deskmat %q for owner %q: %w", dm.ID, ownerID, err)
	}

	return &updated, nil
}

// Delete implements repository.DeskmatRepository. Idempotent: a
// nonexistent id is not an error.
func (r *DeskmatRepository) Delete(ctx context.Context, id string) error {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return fmt.Errorf("deleting deskmat %q: %w", id, repository.ErrNoUserID)
	}

	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: &r.tableName,
		Key:       deskmatKey(ownerID, id),
	})
	if err != nil {
		return fmt.Errorf("deleting deskmat %q for owner %q: %w", id, ownerID, err)
	}

	return nil
}

// DeleteAll implements repository.DeskmatRepository.
func (r *DeskmatRepository) DeleteAll(ctx context.Context) error {
	return deleteOwnerItems(ctx, r.client, r.tableName)
}

// AddImage implements repository.DeskmatRepository. One UpdateItem sets
// images.<id> = {path, seq, status: pending}. Seq is time.Now().UnixNano(),
// so a new image sorts after every existing one without reading the current
// max (see [repository.KeyboardImageEntry] for the wall-clock caveat). The condition
// rejects a missing deskmat, a deskmat already at MaxImagesPerItem, or a
// duplicate id server-side, so concurrent adds can't overshoot the cap; on
// failure the returned item tells the three apart.
func (r *DeskmatRepository) AddImage(ctx context.Context, deskmatID string, image repository.DeskmatImage) error {
	if image.ImageID == "" {
		return fmt.Errorf("adding image to deskmat %q: %w", deskmatID, errEmptyDeskmatImageID)
	}

	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return fmt.Errorf("adding image to deskmat %q: %w", deskmatID, repository.ErrNoUserID)
	}

	imagePath, ok := mapKey("images", image.ImageID)
	if !ok {
		return fmt.Errorf("adding image %q to deskmat: %w", image.ImageID, errInvalidMapKey)
	}
	entry := repository.DeskmatImageEntry{Path: image.Path, Seq: int(time.Now().UnixNano()), Status: repository.ImageStatusPending}
	update := expression.Set(imagePath, expression.Value(entry))
	cond := expression.AttributeExists(expression.Name("id")).
		And(expression.AttributeNotExists(imagePath)).
		And(expression.Size(expression.Name("images")).LessThan(expression.Value(repository.MaxImagesPerItem)))

	expr, err := expression.NewBuilder().WithUpdate(update).WithCondition(cond).Build()
	if err != nil {
		return fmt.Errorf("building add-image expression for deskmat %q: %w", deskmatID, err)
	}

	_, err = r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       deskmatKey(ownerID, deskmatID),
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
				return fmt.Errorf("adding image %q to deskmat %q: %w", image.ImageID, deskmatID, repository.ErrImageLimitReached)
			}
			return fmt.Errorf("adding image %q to deskmat %q: %w", image.ImageID, deskmatID, errDuplicateDeskmatImageID)
		}
		return fmt.Errorf("adding image %q to deskmat %q owner %q: %w", image.ImageID, deskmatID, ownerID, err)
	}

	return nil
}

// deskmatExists is a strongly consistent existence check for classifying a
// compound-condition failure.
func (r *DeskmatRepository) deskmatExists(ctx context.Context, ownerID, id string) (bool, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      &r.tableName,
		Key:            deskmatKey(ownerID, id),
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return false, err
	}
	return len(out.Item) > 0, nil
}

// DeleteImage implements repository.DeskmatRepository. REMOVE images.<id>
// under attribute_exists(images.<id>), with ALL_OLD so the removed entry's
// path is the returned key. A missing id (condition fails but the deskmat
// exists) is a nil-nil success.
func (r *DeskmatRepository) DeleteImage(ctx context.Context, deskmatID, imageID string) (*repository.DeskmatImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return nil, fmt.Errorf("deleting image from deskmat %q: %w", deskmatID, repository.ErrNoUserID)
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
		return nil, fmt.Errorf("building delete-image expression for deskmat %q: %w", deskmatID, err)
	}

	out, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       deskmatKey(ownerID, deskmatID),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
		ReturnValues:              types.ReturnValueAllOld,
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return r.classifyDeleteImageConflict(ctx, ownerID, deskmatID)
		}
		return nil, fmt.Errorf("deleting image %q from deskmat %q owner %q: %w", imageID, deskmatID, ownerID, err)
	}

	var old repository.Deskmat
	if err := attributevalue.UnmarshalMap(out.Attributes, &old); err != nil {
		return nil, fmt.Errorf("unmarshalling pre-delete deskmat %q for owner %q: %w", deskmatID, ownerID, err)
	}
	entry, ok := old.Images[imageID]
	if !ok {
		return nil, nil //nolint:nilnil // no such image already absent is a valid, expected result
	}
	return &entry.Path, nil
}

// classifyDeleteImageConflict: deskmat gone -> ErrNotFound; deskmat
// present means the image id simply wasn't there -> nil-nil (idempotent).
func (r *DeskmatRepository) classifyDeleteImageConflict(ctx context.Context, ownerID, deskmatID string) (*repository.DeskmatImageKey, error) {
	exists, err := r.deskmatExists(ctx, ownerID, deskmatID)
	if err != nil {
		return nil, fmt.Errorf("classifying delete-image conflict for deskmat %q: %w", deskmatID, err)
	}
	if !exists {
		return nil, repository.ErrNotFound
	}
	return nil, nil //nolint:nilnil // no such image already absent is a valid, expected result
}

// SetImageStatus implements repository.DeskmatRepository.
func (r *DeskmatRepository) SetImageStatus(ctx context.Context, ownerID, deskmatID, imageID string, forPath repository.DeskmatImageKey, from, to repository.ImageStatus, reason *string) (bool, error) {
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
		return false, fmt.Errorf("building image status update for deskmat %q: %w", deskmatID, err)
	}

	_, err = r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       deskmatKey(ownerID, deskmatID),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return false, nil
		}
		return false, fmt.Errorf("setting image %q status for deskmat %q owner %q: %w", imageID, deskmatID, ownerID, err)
	}

	return true, nil
}
