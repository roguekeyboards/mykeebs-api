package dynamo

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ArtisanRepository is the DynamoDB-backed repository.ArtisanRepository.
type ArtisanRepository struct {
	client    dynamoAPI
	tableName string
}

var _ repository.ArtisanRepository = (*ArtisanRepository)(nil)

// NewArtisanRepository returns an ArtisanRepository backed by client.
func NewArtisanRepository(client *dynamodb.Client, tableName string) *ArtisanRepository {
	return &ArtisanRepository{client: client, tableName: tableName}
}

// List implements repository.ArtisanRepository.
func (r *ArtisanRepository) List(
	ctx context.Context,
	ownerID string,
	visibilities []repository.Visibility,
	keycapSetID string,
	limit int,
	cursor string,
) ([]repository.Artisan, string, error) {
	// No visibility tier is readable, so nothing can match - short-circuit
	// rather than build a Query with an empty IN(...) filter (which the
	// expression builder below would panic constructing).
	if len(visibilities) == 0 {
		return []repository.Artisan{}, "", nil
	}

	startKey, cursorKeycapSetID, err := decodeOwnerCursor(cursor, ownerID)
	if err != nil {
		return nil, "", err
	}
	if len(startKey) > 0 && cursorKeycapSetID != keycapSetID {
		return nil, "", fmt.Errorf("%w: keycap set filter changed since this cursor was issued", repository.ErrInvalidCursor)
	}

	visValues := make([]expression.OperandBuilder, len(visibilities))
	for i, v := range visibilities {
		visValues[i] = expression.Value(v)
	}

	filter := expression.Name("visibility").In(visValues[0], visValues[1:]...)
	if keycapSetID != "" {
		filter = filter.And(expression.Name("keycap_set_id").Equal(expression.Value(keycapSetID)))
	}

	builder := expression.NewBuilder().
		WithKeyCondition(expression.Key("user_id").Equal(expression.Value(ownerID))).
		WithFilter(filter)

	expr, err := builder.Build()
	if err != nil {
		return nil, "", fmt.Errorf("building artisan list expression: %w", err)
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
		return nil, "", fmt.Errorf("querying artisans for owner %q: %w", ownerID, err)
	}

	artisans := []repository.Artisan{}
	if err := attributevalue.UnmarshalListOfMaps(items, &artisans); err != nil {
		return nil, "", fmt.Errorf("unmarshalling artisans for owner %q: %w", ownerID, err)
	}

	nextCursor, err := encodeCursor(lastKey, "", keycapSetID)
	if err != nil {
		return nil, "", fmt.Errorf("encoding next cursor: %w", err)
	}

	return artisans, nextCursor, nil
}

// Get implements repository.ArtisanRepository.
func (r *ArtisanRepository) Get(ctx context.Context, ownerID, id string) (*repository.Artisan, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"user_id": &types.AttributeValueMemberS{Value: ownerID},
			"id":      &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("getting artisan %q for owner %q: %w", id, ownerID, err)
	}

	if len(out.Item) == 0 {
		return nil, repository.ErrNotFound
	}

	var a repository.Artisan
	if err := attributevalue.UnmarshalMap(out.Item, &a); err != nil {
		return nil, fmt.Errorf("unmarshalling artisan %q for owner %q: %w", id, ownerID, err)
	}

	return &a, nil
}

// Create implements repository.ArtisanRepository.
func (r *ArtisanRepository) Create(ctx context.Context, a repository.Artisan) (*repository.Artisan, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return nil, fmt.Errorf("creating artisan %q: %w", a.ID, repository.ErrNoUserID)
	}
	a.UserID = ownerID

	item, err := attributevalue.MarshalMap(a)
	if err != nil {
		return nil, fmt.Errorf("marshalling artisan %q for owner %q: %w", a.ID, a.UserID, err)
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
		return nil, fmt.Errorf("creating artisan %q for owner %q: %w", a.ID, a.UserID, err)
	}

	return &a, nil
}

// artisanKey builds the base-table primary key for an artisan.
func artisanKey(ownerID, artisanID string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"user_id": &types.AttributeValueMemberS{Value: ownerID},
		"id":      &types.AttributeValueMemberS{Value: artisanID},
	}
}

// Update rewrites the caller's artisan from the request body with a single
// UpdateItem. The image attributes aren't named, so they carry forward.
// id is the sort key, so a failed attribute_exists(id) can only mean the
// artisan is gone -> ErrNotFound.
func (r *ArtisanRepository) Update(ctx context.Context, a repository.Artisan) (*repository.Artisan, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return nil, fmt.Errorf("updating artisan %q: %w", a.ID, repository.ErrNoUserID)
	}

	update := expression.
		Set(expression.Name("maker"), expression.Value(a.Maker)).
		Set(expression.Name("name"), expression.Value(a.Name)).
		Set(expression.Name("purchase"), expression.Value(a.Purchase)).
		Set(expression.Name("visibility"), expression.Value(a.Visibility))
	update = setOrRemovePtr(update, "colorway", a.Colorway)
	update = setOrRemovePtr(update, "size", a.Size)
	update = setOrRemovePtr(update, "profile", a.Profile)
	update = setOrRemovePtr(update, "row", a.Row)
	update = setOrRemovePtr(update, "material", a.Material)
	update = setOrRemovePtr(update, "keycap_set_id", a.KeycapSetID)
	update = setOrRemovePtr(update, "notes", a.Notes)

	expr, err := expression.NewBuilder().
		WithUpdate(update).
		WithCondition(expression.AttributeExists(expression.Name("id"))).
		Build()
	if err != nil {
		return nil, fmt.Errorf("building artisan update expression for artisan %q: %w", a.ID, err)
	}

	out, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       artisanKey(ownerID, a.ID),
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
		return nil, fmt.Errorf("updating artisan %q for owner %q: %w", a.ID, ownerID, err)
	}

	var updated repository.Artisan
	if err := attributevalue.UnmarshalMap(out.Attributes, &updated); err != nil {
		return nil, fmt.Errorf("unmarshalling updated artisan %q for owner %q: %w", a.ID, ownerID, err)
	}

	return &updated, nil
}

// Delete implements repository.ArtisanRepository. Idempotent: a
// nonexistent id is not an error.
func (r *ArtisanRepository) Delete(ctx context.Context, id string) error {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return fmt.Errorf("deleting artisan %q: %w", id, repository.ErrNoUserID)
	}

	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: &r.tableName,
		Key:       artisanKey(ownerID, id),
	})
	if err != nil {
		return fmt.Errorf("deleting artisan %q for owner %q: %w", id, ownerID, err)
	}

	return nil
}

// DeleteAll implements repository.ArtisanRepository.
func (r *ArtisanRepository) DeleteAll(ctx context.Context) error {
	return deleteOwnerItems(ctx, r.client, r.tableName)
}

// SetImagePath implements repository.ArtisanRepository.
func (r *ArtisanRepository) SetImagePath(ctx context.Context, id string, key repository.ArtisanImageKey) error {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return fmt.Errorf("setting image path for artisan %q: %w", id, repository.ErrNoUserID)
	}

	update := expression.Set(expression.Name("image_path"), expression.Value(key)).
		Set(expression.Name("image_status"), expression.Value(repository.ImageStatusPending)).
		Remove(expression.Name("image_rejection_reason"))
	expr, err := expression.NewBuilder().
		WithUpdate(update).
		WithCondition(expression.AttributeExists(expression.Name("id"))).
		Build()
	if err != nil {
		return fmt.Errorf("building image path update for artisan %q: %w", id, err)
	}

	_, err = r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       artisanKey(ownerID, id),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return repository.ErrNotFound
		}
		return fmt.Errorf("setting image path for artisan %q owner %q: %w", id, ownerID, err)
	}

	return nil
}

// ClearImagePath implements repository.ArtisanRepository. ALL_OLD reports the
// key that was cleared, or nil when nothing was set.
func (r *ArtisanRepository) ClearImagePath(ctx context.Context, id string) (*repository.ArtisanImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return nil, fmt.Errorf("clearing image path for artisan %q: %w", id, repository.ErrNoUserID)
	}

	update := expression.Remove(expression.Name("image_path")).
		Remove(expression.Name("image_status")).
		Remove(expression.Name("image_rejection_reason"))
	expr, err := expression.NewBuilder().
		WithUpdate(update).
		WithCondition(expression.AttributeExists(expression.Name("id"))).
		Build()
	if err != nil {
		return nil, fmt.Errorf("building image path clear for artisan %q: %w", id, err)
	}

	out, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       artisanKey(ownerID, id),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
		ReturnValues:              types.ReturnValueAllOld,
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("clearing image path for artisan %q owner %q: %w", id, ownerID, err)
	}

	old := struct {
		ImagePath *repository.ArtisanImageKey `dynamodbav:"image_path"`
	}{}
	if err := attributevalue.UnmarshalMap(out.Attributes, &old); err != nil {
		return nil, fmt.Errorf("unmarshalling cleared artisan %q image path for owner %q: %w", id, ownerID, err)
	}
	if old.ImagePath == nil {
		return nil, nil //nolint:nilnil // no image already set is a valid, expected result
	}

	return old.ImagePath, nil
}

// SetImageStatus implements repository.ArtisanRepository.
func (r *ArtisanRepository) SetImageStatus(ctx context.Context, ownerID, id string, forPath repository.ArtisanImageKey, from, to repository.ImageStatus, reason *string) (bool, error) {
	update := statusUpdate(expression.Name("image_status"), expression.Name("image_rejection_reason"), to, reason)
	cond := expression.AttributeExists(expression.Name("id")).
		And(expression.Name("image_path").Equal(expression.Value(forPath))).
		And(statusIs(expression.Name("image_status"), from))

	expr, err := expression.NewBuilder().WithUpdate(update).WithCondition(cond).Build()
	if err != nil {
		return false, fmt.Errorf("building image status update for artisan %q: %w", id, err)
	}

	_, err = r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       artisanKey(ownerID, id),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return false, nil
		}
		return false, fmt.Errorf("setting image status for artisan %q owner %q: %w", id, ownerID, err)
	}

	return true, nil
}
