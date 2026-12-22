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
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

var (
	errEmptyBuildImageID     = errors.New("image id must not be empty")
	errDuplicateBuildImageID = errors.New("image id already exists for this build")
)

// BuildRepository is the DynamoDB-backed repository.BuildRepository.
type BuildRepository struct {
	client    dynamoAPI
	tableName string
}

var _ repository.BuildRepository = (*BuildRepository)(nil)

// NewBuildRepository returns a BuildRepository backed by client.
func NewBuildRepository(client *dynamodb.Client, tableName string) *BuildRepository {
	return &BuildRepository{client: client, tableName: tableName}
}

// List implements repository.BuildRepository.
func (r *BuildRepository) List(
	ctx context.Context,
	ownerID string,
	visibilities []repository.Visibility,
	keyboardID string,
	limit int,
	cursor string,
) ([]repository.Build, string, error) {
	// The expression builder panics on an empty IN(...).
	if len(visibilities) == 0 {
		return []repository.Build{}, "", nil
	}

	startKey, cursorKeyboardID, err := decodeOwnerCursor(cursor, ownerID)
	if err != nil {
		return nil, "", err
	}
	if len(startKey) > 0 && cursorKeyboardID != keyboardID {
		return nil, "", fmt.Errorf("%w: keyboard filter changed since this cursor was issued", repository.ErrInvalidCursor)
	}
	if id, ok := startKey["id"].(*types.AttributeValueMemberS); ok && id.Value >= refMarkerPrefix {
		return nil, "", fmt.Errorf("%w: cursor is outside the builds key range", repository.ErrInvalidCursor)
	}

	visValues := make([]expression.OperandBuilder, len(visibilities))
	for i, v := range visibilities {
		visValues[i] = expression.Value(v)
	}

	filter := expression.Name("visibility").In(visValues[0], visValues[1:]...)
	if keyboardID != "" {
		filter = filter.And(expression.Name("keyboard").Equal(expression.Value(keyboardID)))
	}

	builder := expression.NewBuilder().
		WithKeyCondition(expression.Key("user_id").Equal(expression.Value(ownerID)).
			And(expression.Key("id").LessThan(expression.Value(refMarkerPrefix)))).
		WithFilter(filter)

	expr, err := builder.Build()
	if err != nil {
		return nil, "", fmt.Errorf("building build list expression: %w", err)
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
		return nil, "", fmt.Errorf("querying builds for owner %q: %w", ownerID, err)
	}

	builds := []repository.Build{}
	if err := attributevalue.UnmarshalListOfMaps(items, &builds); err != nil {
		return nil, "", fmt.Errorf("unmarshalling builds for owner %q: %w", ownerID, err)
	}

	nextCursor, err := encodeCursor(lastKey, "", keyboardID)
	if err != nil {
		return nil, "", fmt.Errorf("encoding next cursor: %w", err)
	}

	return builds, nextCursor, nil
}

// Get implements repository.BuildRepository.
func (r *BuildRepository) Get(ctx context.Context, ownerID, id string) (*repository.Build, error) {
	return r.get(ctx, ownerID, id, false)
}

func (r *BuildRepository) get(ctx context.Context, ownerID, id string, consistent bool) (*repository.Build, error) {
	in := &dynamodb.GetItemInput{
		TableName: &r.tableName,
		Key:       buildKey(ownerID, id),
	}
	if consistent {
		in.ConsistentRead = aws.Bool(true)
	}
	out, err := r.client.GetItem(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("getting build %q for owner %q: %w", id, ownerID, err)
	}

	if len(out.Item) == 0 {
		return nil, repository.ErrNotFound
	}

	var b repository.Build
	if err := attributevalue.UnmarshalMap(out.Item, &b); err != nil {
		return nil, fmt.Errorf("unmarshalling build %q for owner %q: %w", id, ownerID, err)
	}

	return &b, nil
}

// Create implements repository.BuildRepository.
func (r *BuildRepository) Create(ctx context.Context, b repository.Build) (*repository.Build, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return nil, fmt.Errorf("creating build %q: %w", b.ID, repository.ErrNoUserID)
	}
	b.UserID = ownerID
	b.BuildType = b.EffectiveBuildType()

	item, err := attributevalue.MarshalMap(b)
	if err != nil {
		return nil, fmt.Errorf("marshalling build %q for owner %q: %w", b.ID, b.UserID, err)
	}
	// DynamoDB can't set images.<id> unless the map exists.
	if _, ok := item["images"]; !ok {
		item["images"] = &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{}}
	}

	transactItems := []types.TransactWriteItem{
		{
			Put: &types.Put{
				TableName:           &r.tableName,
				Item:                item,
				ConditionExpression: aws.String("attribute_not_exists(id)"),
			},
		},
	}
	for _, m := range deriveRefMarkers(ownerID, b) {
		transactItems = append(transactItems, putMarkerTransactItem(r.tableName, m))
	}

	_, err = r.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: transactItems})
	if err != nil {
		switch {
		case isConditionalCheckFailed(err):
			return nil, repository.ErrAlreadyExists
		case isTransactionConflict(err):
			return nil, repository.ErrMutationConflict
		default:
			return nil, fmt.Errorf("creating build %q for owner %q: %w", b.ID, b.UserID, err)
		}
	}

	return &b, nil
}

func isConditionalCheckFailed(err error) bool {
	return hasCancellationReason(err, "ConditionalCheckFailed")
}

func isTransactionConflict(err error) bool {
	return hasCancellationReason(err, "TransactionConflict")
}

func hasCancellationReason(err error, code string) bool {
	txErr, ok := errors.AsType[*types.TransactionCanceledException](err)
	if !ok {
		return false
	}
	for _, reason := range txErr.CancellationReasons {
		if reason.Code != nil && *reason.Code == code {
			return true
		}
	}
	return false
}

const maxBuildMutationAttempts = 3

func buildKey(ownerID, buildID string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"user_id": &types.AttributeValueMemberS{Value: ownerID},
		"id":      &types.AttributeValueMemberS{Value: buildID},
	}
}

// Update implements repository.BuildRepository.
func (r *BuildRepository) Update(ctx context.Context, b repository.Build) (*repository.Build, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return nil, fmt.Errorf("updating build %q: %w", b.ID, repository.ErrNoUserID)
	}

	update := expression.
		Set(expression.Name("keyboard"), expression.Value(b.Keyboard)).
		Set(expression.Name("switches"), expression.Value(b.Switches)).
		Set(expression.Name("ec_parts"), expression.Value(b.ECParts)).
		Set(expression.Name("build_type"), expression.Value(b.EffectiveBuildType())).
		Set(expression.Name("keycap_kits"), expression.Value(b.KeycapKits)).
		Set(expression.Name("artisans"), expression.Value(b.Artisans)).
		Set(expression.Name("visibility"), expression.Value(b.Visibility))
	update = setOrRemovePtr(update, "plate", b.Plate)
	update = setOrRemovePtr(update, "pcb", b.PCB)
	update = setOrRemovePtr(update, "case_mount_type", b.CaseMountType)
	update = setOrRemovePtr(update, "stabs", b.Stabs)
	update = setOrRemovePtr(update, "foam", b.Foam)
	update = setOrRemovePtr(update, "build_date", b.BuildDate)
	update = setOrRemovePtr(update, "notes", b.Notes)

	expr, err := expression.NewBuilder().
		WithUpdate(update).
		WithCondition(expression.AttributeExists(expression.Name("id"))).
		Build()
	if err != nil {
		return nil, fmt.Errorf("building build update expression for build %q: %w", b.ID, err)
	}

	b.UserID = ownerID
	newMarkers := deriveRefMarkers(ownerID, b)

	for range maxBuildMutationAttempts {
		existing, err := r.Get(ctx, ownerID, b.ID)
		if err != nil {
			return nil, err
		}
		toAdd, toRemove := diffRefMarkers(deriveRefMarkers(ownerID, *existing), newMarkers)

		transactItems := []types.TransactWriteItem{
			{Update: &types.Update{
				TableName:                 &r.tableName,
				Key:                       buildKey(ownerID, b.ID),
				UpdateExpression:          expr.Update(),
				ConditionExpression:       expr.Condition(),
				ExpressionAttributeNames:  expr.Names(),
				ExpressionAttributeValues: expr.Values(),
			}},
		}
		for _, m := range toAdd {
			transactItems = append(transactItems, putMarkerTransactItem(r.tableName, m))
		}
		for _, m := range toRemove {
			transactItems = append(transactItems, deleteMarkerTransactItem(r.tableName, m))
		}

		_, err = r.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: transactItems})
		if err == nil {
			return r.get(ctx, ownerID, b.ID, true)
		}

		switch classifyBuildTxConflict(err) {
		case buildTxConflictGone:
			return nil, repository.ErrNotFound
		case buildTxConflictRetry:
			log.FromContext(ctx).Warn("build update retry", log.BuildID, b.ID)
			continue
		case buildTxConflictNone:
			return nil, fmt.Errorf("updating build %q for owner %q: %w", b.ID, ownerID, err)
		}
	}

	return nil, fmt.Errorf("updating build %q owner %q: %w", b.ID, ownerID, repository.ErrMutationConflict)
}

type buildTxConflict int

const (
	buildTxConflictNone buildTxConflict = iota
	buildTxConflictGone
	buildTxConflictRetry
)

// classifyBuildTxConflict classifies a TransactWriteItems cancellation whose
// first item is the build.
func classifyBuildTxConflict(err error) buildTxConflict {
	txErr, ok := errors.AsType[*types.TransactionCanceledException](err)
	if !ok {
		return buildTxConflictNone
	}
	for _, reason := range txErr.CancellationReasons {
		if reason.Code != nil && *reason.Code == "TransactionConflict" {
			return buildTxConflictRetry
		}
	}
	if len(txErr.CancellationReasons) > 0 && txErr.CancellationReasons[0].Code != nil &&
		*txErr.CancellationReasons[0].Code == "ConditionalCheckFailed" {
		return buildTxConflictGone
	}
	return buildTxConflictNone
}

// Delete implements repository.BuildRepository.
func (r *BuildRepository) Delete(ctx context.Context, id string) error {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return fmt.Errorf("deleting build %q: %w", id, repository.ErrNoUserID)
	}

	for range maxBuildMutationAttempts {
		existing, err := r.Get(ctx, ownerID, id)
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}

		transactItems := []types.TransactWriteItem{
			{Delete: &types.Delete{TableName: &r.tableName, Key: buildKey(ownerID, id)}},
		}
		for _, m := range deriveRefMarkers(ownerID, *existing) {
			transactItems = append(transactItems, deleteMarkerTransactItem(r.tableName, m))
		}

		_, err = r.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: transactItems})
		if err == nil {
			return nil
		}

		if classifyBuildTxConflict(err) == buildTxConflictRetry {
			log.FromContext(ctx).Warn("build delete retry", log.BuildID, id)
			continue
		}
		return fmt.Errorf("deleting build %q for owner %q: %w", id, ownerID, err)
	}

	return fmt.Errorf("deleting build %q owner %q: %w", id, ownerID, repository.ErrMutationConflict)
}

// DeleteAll implements repository.BuildRepository.
func (r *BuildRepository) DeleteAll(ctx context.Context) error {
	return deleteOwnerItems(ctx, r.client, r.tableName)
}

// AddImage implements repository.BuildRepository.
func (r *BuildRepository) AddImage(ctx context.Context, buildID string, image repository.BuildImage) error {
	if image.ImageID == "" {
		return fmt.Errorf("adding image to build %q: %w", buildID, errEmptyBuildImageID)
	}

	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return fmt.Errorf("adding image to build %q: %w", buildID, repository.ErrNoUserID)
	}

	imagePath, ok := mapKey("images", image.ImageID)
	if !ok {
		return fmt.Errorf("adding image %q to build: %w", image.ImageID, errInvalidMapKey)
	}
	entry := repository.BuildImageEntry{Path: image.Path, Seq: int(time.Now().UnixNano()), Status: repository.ImageStatusPending}
	update := expression.Set(imagePath, expression.Value(entry))
	cond := expression.AttributeExists(expression.Name("id")).
		And(expression.AttributeNotExists(imagePath)).
		And(expression.Size(expression.Name("images")).LessThan(expression.Value(repository.MaxImagesPerItem)))

	expr, err := expression.NewBuilder().WithUpdate(update).WithCondition(cond).Build()
	if err != nil {
		return fmt.Errorf("building add-image expression for build %q: %w", buildID, err)
	}

	_, err = r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       buildKey(ownerID, buildID),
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
				return fmt.Errorf("adding image %q to build %q: %w", image.ImageID, buildID, repository.ErrImageLimitReached)
			}
			return fmt.Errorf("adding image %q to build %q: %w", image.ImageID, buildID, errDuplicateBuildImageID)
		}
		return fmt.Errorf("adding image %q to build %q owner %q: %w", image.ImageID, buildID, ownerID, err)
	}

	return nil
}

func (r *BuildRepository) buildExists(ctx context.Context, ownerID, id string) (bool, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      &r.tableName,
		Key:            buildKey(ownerID, id),
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return false, err
	}
	return len(out.Item) > 0, nil
}

// DeleteImage implements repository.BuildRepository.
func (r *BuildRepository) DeleteImage(ctx context.Context, buildID, imageID string) (*repository.BuildImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return nil, fmt.Errorf("deleting image from build %q: %w", buildID, repository.ErrNoUserID)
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
		return nil, fmt.Errorf("building delete-image expression for build %q: %w", buildID, err)
	}

	out, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       buildKey(ownerID, buildID),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
		ReturnValues:              types.ReturnValueAllOld,
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return r.classifyDeleteImageConflict(ctx, ownerID, buildID)
		}
		return nil, fmt.Errorf("deleting image %q from build %q owner %q: %w", imageID, buildID, ownerID, err)
	}

	var old repository.Build
	if err := attributevalue.UnmarshalMap(out.Attributes, &old); err != nil {
		return nil, fmt.Errorf("unmarshalling pre-delete build %q for owner %q: %w", buildID, ownerID, err)
	}
	entry, ok := old.Images[imageID]
	if !ok {
		return nil, nil //nolint:nilnil // no such image already absent is a valid, expected result
	}
	return &entry.Path, nil
}

func (r *BuildRepository) classifyDeleteImageConflict(ctx context.Context, ownerID, buildID string) (*repository.BuildImageKey, error) {
	exists, err := r.buildExists(ctx, ownerID, buildID)
	if err != nil {
		return nil, fmt.Errorf("classifying delete-image conflict for build %q: %w", buildID, err)
	}
	if !exists {
		return nil, repository.ErrNotFound
	}
	return nil, nil //nolint:nilnil // no such image already absent is a valid, expected result
}

// ReorderImages implements repository.BuildRepository.
func (r *BuildRepository) ReorderImages(ctx context.Context, buildID string, imageIDs []string) error {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return fmt.Errorf("reordering images of build %q: %w", buildID, repository.ErrNoUserID)
	}

	if err := reorderImages(ctx, r.client, r.tableName, buildKey(ownerID, buildID), imageIDs); err != nil {
		return fmt.Errorf("reordering images of build %q owner %q: %w", buildID, ownerID, err)
	}
	return nil
}

// SetImageStatus implements repository.BuildRepository.
func (r *BuildRepository) SetImageStatus(ctx context.Context, ownerID, buildID, imageID string, forPath repository.BuildImageKey, from, to repository.ImageStatus, reason *string) (bool, error) {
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
		return false, fmt.Errorf("building image status update for build %q: %w", buildID, err)
	}

	_, err = r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 &r.tableName,
		Key:                       buildKey(ownerID, buildID),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return false, nil
		}
		return false, fmt.Errorf("setting image %q status for build %q owner %q: %w", imageID, buildID, ownerID, err)
	}

	return true, nil
}
