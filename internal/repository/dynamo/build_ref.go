package dynamo

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

const buildRefIndexName = "BuildRefIndex"

// refMarker is stored as its own item so BuildRefIndex can find a build by
// what it references.
type refMarker struct {
	ownerID string
	refType repository.RefType
	refID   string
	buildID string
}

func (m refMarker) sortKey() string {
	return fmt.Sprintf("%s%s#%s#%s", refMarkerPrefix, m.refType, m.refID, m.buildID)
}

// The z sorts markers after every build id, so List never reads one.
const refMarkerPrefix = "zREF#"

// deriveRefMarkers collapses duplicates, since one transaction can't write
// the same item twice.
func deriveRefMarkers(ownerID string, b repository.Build) []refMarker {
	var markers []refMarker

	if b.Keyboard != "" {
		markers = append(markers, refMarker{ownerID: ownerID, refType: repository.RefTypeKeyboard, refID: b.Keyboard, buildID: b.ID})
	}

	for _, entry := range b.Switches {
		markers = append(markers, refMarker{ownerID: ownerID, refType: repository.RefTypeSwitch, refID: entry.Switch, buildID: b.ID})
	}

	for _, entry := range b.ECParts {
		markers = append(markers, refMarker{ownerID: ownerID, refType: repository.RefTypeECPart, refID: entry.ECPart, buildID: b.ID})
	}

	for _, entry := range b.KeycapKits {
		refID := fmt.Sprintf("%s#%s", entry.KeycapSet, entry.Kit)
		markers = append(markers, refMarker{ownerID: ownerID, refType: repository.RefTypeKeycapKit, refID: refID, buildID: b.ID})
	}

	for _, id := range b.Artisans {
		markers = append(markers, refMarker{ownerID: ownerID, refType: repository.RefTypeArtisan, refID: id, buildID: b.ID})
	}

	slices.SortFunc(markers, func(a, b refMarker) int { return strings.Compare(a.sortKey(), b.sortKey()) })
	return slices.Compact(markers)
}

func diffRefMarkers(oldMarkers, newMarkers []refMarker) (toAdd, toRemove []refMarker) {
	oldSet := make(map[refMarker]bool, len(oldMarkers))
	for _, m := range oldMarkers {
		oldSet[m] = true
	}
	newSet := make(map[refMarker]bool, len(newMarkers))
	for _, m := range newMarkers {
		newSet[m] = true
	}

	for _, m := range newMarkers {
		if !oldSet[m] {
			toAdd = append(toAdd, m)
		}
	}
	for _, m := range oldMarkers {
		if !newSet[m] {
			toRemove = append(toRemove, m)
		}
	}

	return toAdd, toRemove
}

func putMarkerTransactItem(tableName string, m refMarker) types.TransactWriteItem {
	return types.TransactWriteItem{
		Put: &types.Put{
			TableName: aws.String(tableName),
			Item: map[string]types.AttributeValue{
				"user_id":   &types.AttributeValueMemberS{Value: m.ownerID},
				"id":        &types.AttributeValueMemberS{Value: m.sortKey()},
				"item_type": &types.AttributeValueMemberS{Value: "build_ref_marker"},
				"ref_type":  &types.AttributeValueMemberS{Value: string(m.refType)},
				"ref_id":    &types.AttributeValueMemberS{Value: m.refID},
				"build_id":  &types.AttributeValueMemberS{Value: m.buildID},
			},
		},
	}
}

func deleteMarkerTransactItem(tableName string, m refMarker) types.TransactWriteItem {
	return types.TransactWriteItem{
		Delete: &types.Delete{
			TableName: aws.String(tableName),
			Key: map[string]types.AttributeValue{
				"user_id": &types.AttributeValueMemberS{Value: m.ownerID},
				"id":      &types.AttributeValueMemberS{Value: m.sortKey()},
			},
		},
	}
}

// FindBuildsReferencingKeyboard implements repository.BuildRepository.
func (r *BuildRepository) FindBuildsReferencingKeyboard(ctx context.Context, ownerID, keyboardID string) ([]string, error) {
	return r.findReferencingBuilds(ctx, ownerID, repository.RefTypeKeyboard, keyboardID)
}

// FindBuildsReferencingSwitch implements repository.BuildRepository.
func (r *BuildRepository) FindBuildsReferencingSwitch(ctx context.Context, ownerID, switchID string) ([]string, error) {
	return r.findReferencingBuilds(ctx, ownerID, repository.RefTypeSwitch, switchID)
}

// FindBuildsReferencingECPart implements repository.BuildRepository.
func (r *BuildRepository) FindBuildsReferencingECPart(ctx context.Context, ownerID, ecPartID string) ([]string, error) {
	return r.findReferencingBuilds(ctx, ownerID, repository.RefTypeECPart, ecPartID)
}

// FindBuildsReferencingArtisan implements repository.BuildRepository.
func (r *BuildRepository) FindBuildsReferencingArtisan(ctx context.Context, ownerID, artisanID string) ([]string, error) {
	return r.findReferencingBuilds(ctx, ownerID, repository.RefTypeArtisan, artisanID)
}

// FindBuildsReferencingKeycapKit implements repository.BuildRepository.
func (r *BuildRepository) FindBuildsReferencingKeycapKit(ctx context.Context, ownerID, keycapSetID, kitID string) ([]string, error) {
	refID := fmt.Sprintf("%s#%s", keycapSetID, kitID)
	return r.findReferencingBuilds(ctx, ownerID, repository.RefTypeKeycapKit, refID)
}

// FindBuildsReferencingKeycapSet implements repository.BuildRepository.
func (r *BuildRepository) FindBuildsReferencingKeycapSet(ctx context.Context, ownerID, keycapSetID string) ([]string, error) {
	prefix := keycapSetID + "#"
	expr, err := expression.NewBuilder().
		WithKeyCondition(expression.Key("user_id").Equal(expression.Value(ownerID)).
			And(expression.Key("ref_id").BeginsWith(prefix))).
		Build()
	if err != nil {
		return nil, fmt.Errorf("building reverse-lookup prefix expression for keycap set %q: %w", keycapSetID, err)
	}

	buildIDs, err := r.queryReferencingBuilds(ctx, repository.RefTypeKeycapKit, prefix, expr)
	if err != nil {
		return nil, err
	}

	slices.Sort(buildIDs)
	return slices.Compact(buildIDs), nil
}

func (r *BuildRepository) findReferencingBuilds(ctx context.Context, ownerID string, refType repository.RefType, refID string) ([]string, error) {
	expr, err := expression.NewBuilder().
		WithKeyCondition(expression.Key("user_id").Equal(expression.Value(ownerID)).
			And(expression.Key("ref_id").Equal(expression.Value(refID)))).
		Build()
	if err != nil {
		return nil, fmt.Errorf("building reverse-lookup expression for %s %q: %w", refType, refID, err)
	}

	return r.queryReferencingBuilds(ctx, refType, refID, expr)
}

func (r *BuildRepository) queryReferencingBuilds(ctx context.Context, refType repository.RefType, refID string, expr expression.Expression) ([]string, error) {
	out, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:                 &r.tableName,
		IndexName:                 aws.String(buildRefIndexName),
		KeyConditionExpression:    expr.KeyCondition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		return nil, fmt.Errorf("querying %s for referencing builds of %s %q: %w", buildRefIndexName, refType, refID, err)
	}

	buildIDs := make([]string, 0, len(out.Items))
	for _, item := range out.Items {
		buildID, ok := item["build_id"].(*types.AttributeValueMemberS)
		if !ok {
			continue
		}
		buildIDs = append(buildIDs, buildID.Value)
	}

	return buildIDs, nil
}
