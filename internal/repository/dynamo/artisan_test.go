package dynamo

import (
	"errors"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/dynamo/mocks"
)

type ArtisanRepositorySuite struct {
	suite.Suite

	mockClient *mocks.MockDynamoAPI
	repo       *ArtisanRepository
}

func TestArtisanRepositorySuite(t *testing.T) {
	suite.Run(t, new(ArtisanRepositorySuite))
}

func (s *ArtisanRepositorySuite) SetupTest() {
	s.mockClient = mocks.NewMockDynamoAPI(s.T())
	s.repo = &ArtisanRepository{client: s.mockClient, tableName: "artisan-table"}
}

func (s *ArtisanRepositorySuite) TestList_Succeeds() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
			return len(in.ExclusiveStartKey) == 0 && *in.Limit == queryReadSize
		})).
		Return(&dynamodb.QueryOutput{
			Items: []map[string]types.AttributeValue{
				{
					"user_id": &types.AttributeValueMemberS{Value: "alice"},
					"id":      &types.AttributeValueMemberS{Value: "a1"},
					"maker":   &types.AttributeValueMemberS{Value: "Rama Works"},
				},
			},
		}, nil)

	artisans, next, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, "", 20, "")

	s.Require().NoError(err)
	s.Empty(next)
	s.Require().Len(artisans, 1)
	s.Equal("a1", artisans[0].ID)
	s.Equal("Rama Works", artisans[0].Maker)
}

func (s *ArtisanRepositorySuite) TestList_KeycapSetIDSet_AddsKeycapSetFilter() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
			nameKey, ok := findExpressionName(in.ExpressionAttributeNames, "keycap_set_id")
			if !ok || !strings.Contains(*in.FilterExpression, nameKey) {
				return false
			}
			for _, v := range in.ExpressionAttributeValues {
				if str, ok := v.(*types.AttributeValueMemberS); ok && str.Value == "ks1" {
					return true
				}
			}
			return false
		})).
		Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}}, nil)

	_, _, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, "ks1", 20, "")

	s.Require().NoError(err)
}

func (s *ArtisanRepositorySuite) TestList_KeycapSetIDEmpty_OmitsKeycapSetFilter() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
			_, ok := findExpressionName(in.ExpressionAttributeNames, "keycap_set_id")
			return !ok
		})).
		Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}}, nil)

	_, _, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, "", 20, "")

	s.Require().NoError(err)
}

func (s *ArtisanRepositorySuite) TestList_CursorFromOtherKeycapSetFilter_ReturnsErrInvalidCursor() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.Anything).
		Return(&dynamodb.QueryOutput{
			Items: []map[string]types.AttributeValue{{
				"user_id": &types.AttributeValueMemberS{Value: "alice"},
				"id":      &types.AttributeValueMemberS{Value: "a1"},
			}},
			LastEvaluatedKey: map[string]types.AttributeValue{
				"user_id": &types.AttributeValueMemberS{Value: "alice"},
				"id":      &types.AttributeValueMemberS{Value: "a1"},
			},
		}, nil).Once()

	_, cursor, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, "ks1", 1, "")
	s.Require().NoError(err)
	s.Require().NotEmpty(cursor)

	artisans, next, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, "ks2", 1, cursor)

	s.Require().ErrorIs(err, repository.ErrInvalidCursor)
	s.Nil(artisans)
	s.Empty(next)
}

func (s *ArtisanRepositorySuite) TestList_EmptyVisibilities_ReturnsEmptySliceWithoutQuerying() {
	artisans, next, err := s.repo.List(s.T().Context(), "alice", nil, "", 20, "")

	s.Require().NoError(err)
	s.NotNil(artisans)
	s.Empty(artisans)
	s.Empty(next)
}

func (s *ArtisanRepositorySuite) TestList_EmptyResult_ReturnsEmptySliceNotNil() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.Anything).
		Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}}, nil)

	artisans, _, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, "", 20, "")

	s.Require().NoError(err)
	s.NotNil(artisans)
	s.Empty(artisans)
}

func (s *ArtisanRepositorySuite) TestList_ReturnsEncodedCursor_WhenMorePagesExist() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.Anything).
		Return(&dynamodb.QueryOutput{
			Items: []map[string]types.AttributeValue{{
				"user_id": &types.AttributeValueMemberS{Value: "alice"},
				"id":      &types.AttributeValueMemberS{Value: "a1"},
			}},
			LastEvaluatedKey: map[string]types.AttributeValue{
				"user_id": &types.AttributeValueMemberS{Value: "alice"},
				"id":      &types.AttributeValueMemberS{Value: "a1"},
			},
		}, nil)

	_, next, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, "", 1, "")

	s.Require().NoError(err)
	s.NotEmpty(next)
}

func (s *ArtisanRepositorySuite) TestList_DecodesCursor_IntoExclusiveStartKey() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
			return len(in.ExclusiveStartKey) == 0
		})).
		Return(&dynamodb.QueryOutput{
			Items: []map[string]types.AttributeValue{{
				"user_id": &types.AttributeValueMemberS{Value: "alice"},
				"id":      &types.AttributeValueMemberS{Value: "a1"},
			}},
			LastEvaluatedKey: map[string]types.AttributeValue{
				"user_id": &types.AttributeValueMemberS{Value: "alice"},
				"id":      &types.AttributeValueMemberS{Value: "a1"},
			},
		}, nil).Once()

	_, cursor, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, "", 1, "")
	s.Require().NoError(err)

	s.mockClient.EXPECT().
		Query(mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
			key, ok := in.ExclusiveStartKey["id"].(*types.AttributeValueMemberS)
			return ok && key.Value == "a1"
		})).
		Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}}, nil).Once()

	_, _, err = s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, "", 20, cursor)
	s.Require().NoError(err)
}

func (s *ArtisanRepositorySuite) TestList_InvalidCursor_ReturnsErrInvalidCursor() {
	artisans, next, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, "", 20, "not-valid-base64!!")

	s.Require().ErrorIs(err, repository.ErrInvalidCursor)
	s.Nil(artisans)
	s.Empty(next)
}

func (s *ArtisanRepositorySuite) TestList_QueryError_Propagates() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	artisans, next, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, "", 20, "")

	s.Require().Error(err)
	s.Nil(artisans)
	s.Empty(next)
}

func (s *ArtisanRepositorySuite) TestGet_Succeeds() {
	s.mockClient.EXPECT().
		GetItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.GetItemInput) bool {
			userID, ok := in.Key["user_id"].(*types.AttributeValueMemberS)
			id, ok2 := in.Key["id"].(*types.AttributeValueMemberS)
			return ok && ok2 && userID.Value == "alice" && id.Value == "a1"
		})).
		Return(&dynamodb.GetItemOutput{
			Item: map[string]types.AttributeValue{
				"user_id": &types.AttributeValueMemberS{Value: "alice"},
				"id":      &types.AttributeValueMemberS{Value: "a1"},
				"maker":   &types.AttributeValueMemberS{Value: "Rama Works"},
			},
		}, nil)

	p, err := s.repo.Get(s.T().Context(), "alice", "a1")

	s.Require().NoError(err)
	s.Equal("a1", p.ID)
	s.Equal("Rama Works", p.Maker)
}

func (s *ArtisanRepositorySuite) TestGet_NotFound_ReturnsErrNotFound() {
	s.mockClient.EXPECT().
		GetItem(mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{Item: map[string]types.AttributeValue{}}, nil)

	p, err := s.repo.Get(s.T().Context(), "alice", "missing")

	s.Require().ErrorIs(err, repository.ErrNotFound)
	s.Nil(p)
}

func (s *ArtisanRepositorySuite) TestGet_GetItemError_Propagates() {
	s.mockClient.EXPECT().
		GetItem(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	p, err := s.repo.Get(s.T().Context(), "alice", "a1")

	s.Require().Error(err)
	s.Nil(p)
}

func (s *ArtisanRepositorySuite) TestCreate_Succeeds() {
	s.mockClient.EXPECT().
		PutItem(mock.Anything, mock.Anything).
		Return(&dynamodb.PutItemOutput{}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	p, err := s.repo.Create(ctx, repository.Artisan{ID: "a1", Maker: "Rama Works"})

	s.Require().NoError(err)
	s.Equal(&repository.Artisan{UserID: "alice", ID: "a1", Maker: "Rama Works"}, p)
}

func (s *ArtisanRepositorySuite) TestCreate_AlreadyExists_ReturnsErrAlreadyExists() {
	s.mockClient.EXPECT().
		PutItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{})

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	p, err := s.repo.Create(ctx, repository.Artisan{ID: "a1"})

	s.Require().ErrorIs(err, repository.ErrAlreadyExists)
	s.Nil(p)
}

func (s *ArtisanRepositorySuite) TestCreate_PutItemError_Propagates() {
	s.mockClient.EXPECT().
		PutItem(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	p, err := s.repo.Create(ctx, repository.Artisan{ID: "a1"})

	s.Require().Error(err)
	s.Require().NotErrorIs(err, repository.ErrAlreadyExists)
	s.Nil(p)
}

func (s *ArtisanRepositorySuite) TestCreate_NoUserIDInContext_ReturnsError() {
	p, err := s.repo.Create(s.T().Context(), repository.Artisan{ID: "a1"})

	s.Require().Error(err)
	s.Nil(p)
}

// updatedItem is a stand-in for an UpdateItem ALL_NEW response.
func (s *ArtisanRepositorySuite) updatedItem() map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"user_id": &types.AttributeValueMemberS{Value: "alice"},
		"id":      &types.AttributeValueMemberS{Value: "a1"},
		"maker":   &types.AttributeValueMemberS{Value: "Rama Works"},
	}
}

func (s *ArtisanRepositorySuite) TestUpdate_Succeeds() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			key := in.Key["id"].(*types.AttributeValueMemberS)
			return key.Value == "a1" &&
				strings.Contains(*in.ConditionExpression, "attribute_exists") &&
				in.ReturnValues == types.ReturnValueAllNew
		})).
		Return(&dynamodb.UpdateItemOutput{Attributes: s.updatedItem()}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	p, err := s.repo.Update(ctx, repository.Artisan{ID: "a1", Maker: "Rama Works"})

	s.Require().NoError(err)
	s.Equal("Rama Works", p.Maker)
}

func (s *ArtisanRepositorySuite) TestUpdate_OmittedOptionalFields_AreRemoved() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			return strings.Contains(*in.UpdateExpression, "REMOVE")
		})).
		Return(&dynamodb.UpdateItemOutput{Attributes: s.updatedItem()}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	_, err := s.repo.Update(ctx, repository.Artisan{ID: "a1", Maker: "Rama Works"})

	s.Require().NoError(err)
}

func (s *ArtisanRepositorySuite) TestUpdate_ReturnsPersistedImagePath() {
	after := s.updatedItem()
	after["image_path"] = &types.AttributeValueMemberS{Value: "artisans/alice/a1/image/ua1"}
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(&dynamodb.UpdateItemOutput{Attributes: after}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	p, err := s.repo.Update(ctx, repository.Artisan{ID: "a1", Maker: "Rama Works"})

	s.Require().NoError(err)
	s.Require().NotNil(p.ImagePath)
	s.Equal(repository.ArtisanImageKey("artisans/alice/a1/image/ua1"), *p.ImagePath)
}

func (s *ArtisanRepositorySuite) TestUpdate_ConditionFails_ReturnsErrNotFound() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{})

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	p, err := s.repo.Update(ctx, repository.Artisan{ID: "a1", Maker: "Rama Works"})

	s.Require().ErrorIs(err, repository.ErrNotFound)
	s.Nil(p)
}

func (s *ArtisanRepositorySuite) TestUpdate_UpdateItemError_Propagates() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	p, err := s.repo.Update(ctx, repository.Artisan{ID: "a1"})

	s.Require().Error(err)
	s.Require().NotErrorIs(err, repository.ErrNotFound)
	s.Nil(p)
}

func (s *ArtisanRepositorySuite) TestUpdate_NoUserIDInContext_ReturnsError() {
	p, err := s.repo.Update(s.T().Context(), repository.Artisan{ID: "a1"})

	s.Require().Error(err)
	s.Nil(p)
}

func (s *ArtisanRepositorySuite) TestDelete_Succeeds() {
	s.mockClient.EXPECT().
		DeleteItem(mock.Anything, mock.Anything).
		Return(&dynamodb.DeleteItemOutput{}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	err := s.repo.Delete(ctx, "a1")

	s.Require().NoError(err)
}

func (s *ArtisanRepositorySuite) TestDelete_NoUserIDInContext_ReturnsError() {
	err := s.repo.Delete(s.T().Context(), "a1")

	s.Require().Error(err)
}

func (s *ArtisanRepositorySuite) TestDelete_DeleteItemError_Propagates() {
	s.mockClient.EXPECT().
		DeleteItem(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	err := s.repo.Delete(ctx, "a1")

	s.Require().Error(err)
}

func (s *ArtisanRepositorySuite) TestSetImagePath_Succeeds() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			return strings.Contains(*in.UpdateExpression, "SET") &&
				strings.Contains(*in.ConditionExpression, "attribute_exists")
		})).
		Return(&dynamodb.UpdateItemOutput{}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	err := s.repo.SetImagePath(ctx, "a1", "artisans/alice/a1/image/ua1")

	s.Require().NoError(err)
}

func (s *ArtisanRepositorySuite) TestSetImagePath_NotFound_ReturnsErrNotFound() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{})

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	err := s.repo.SetImagePath(ctx, "a1", "p")

	s.Require().ErrorIs(err, repository.ErrNotFound)
}

func (s *ArtisanRepositorySuite) TestSetImagePath_UpdateItemError_Propagates() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	err := s.repo.SetImagePath(ctx, "a1", "p")

	s.Require().Error(err)
	s.Require().NotErrorIs(err, repository.ErrNotFound)
}

func (s *ArtisanRepositorySuite) TestSetImagePath_NoUserIDInContext_ReturnsError() {
	err := s.repo.SetImagePath(s.T().Context(), "a1", "p")

	s.Require().Error(err)
}

func (s *ArtisanRepositorySuite) TestClearImagePath_Succeeds() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			return strings.Contains(*in.UpdateExpression, "REMOVE") &&
				in.ReturnValues == types.ReturnValueAllOld
		})).
		Return(&dynamodb.UpdateItemOutput{Attributes: map[string]types.AttributeValue{
			"image_path": &types.AttributeValueMemberS{Value: "artisans/alice/a1/image/ua1"},
		}}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	cleared, err := s.repo.ClearImagePath(ctx, "a1")

	s.Require().NoError(err)
	s.Require().NotNil(cleared)
	s.Equal(repository.ArtisanImageKey("artisans/alice/a1/image/ua1"), *cleared)
}

func (s *ArtisanRepositorySuite) TestClearImagePath_ImageAlreadyAbsent_ReturnsNilWithoutError() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(&dynamodb.UpdateItemOutput{Attributes: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: "a1"},
		}}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	cleared, err := s.repo.ClearImagePath(ctx, "a1")

	s.Require().NoError(err)
	s.Nil(cleared)
}

func (s *ArtisanRepositorySuite) TestClearImagePath_NotFound_ReturnsErrNotFound() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{})

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	cleared, err := s.repo.ClearImagePath(ctx, "a1")

	s.Require().ErrorIs(err, repository.ErrNotFound)
	s.Nil(cleared)
}

func (s *ArtisanRepositorySuite) TestClearImagePath_NoUserIDInContext_ReturnsError() {
	cleared, err := s.repo.ClearImagePath(s.T().Context(), "a1")

	s.Require().Error(err)
	s.Nil(cleared)
}

func (s *ArtisanRepositorySuite) TestSetImagePath_MarksPending() {
	var captured *dynamodb.UpdateItemInput
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			captured = in
			return true
		})).
		Return(&dynamodb.UpdateItemOutput{}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	s.Require().NoError(s.repo.SetImagePath(ctx, "a1", "artisans/alice/a1/image/ua1"))

	s.True(setsAttr(captured, "image_status"))
	s.True(exprValuesContainS(captured.ExpressionAttributeValues, "pending"))
	s.True(removesAttr(captured, "image_rejection_reason"))
}

func (s *ArtisanRepositorySuite) TestClearImagePath_ClearsStatus() {
	var captured *dynamodb.UpdateItemInput
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			captured = in
			return true
		})).
		Return(&dynamodb.UpdateItemOutput{}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	_, err := s.repo.ClearImagePath(ctx, "a1")
	s.Require().NoError(err)

	s.True(removesAttr(captured, "image_status"))
	s.True(removesAttr(captured, "image_rejection_reason"))
}

func (s *ArtisanRepositorySuite) TestSetImageStatus_ConditionedOnPathAndStatus() {
	var captured *dynamodb.UpdateItemInput
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			captured = in
			return true
		})).
		Return(&dynamodb.UpdateItemOutput{}, nil)

	reason := "unprocessable"
	ok, err := s.repo.SetImageStatus(s.T().Context(), "alice", "a1", "artisans/alice/a1/image/ua1", repository.ImageStatusPending, repository.ImageStatusRejected, &reason)

	s.Require().NoError(err)
	s.True(ok)
	s.Equal("alice", captured.Key["user_id"].(*types.AttributeValueMemberS).Value)
	s.Equal("a1", captured.Key["id"].(*types.AttributeValueMemberS).Value)
	s.True(names(captured.ExpressionAttributeNames, "image_path", "image_status"))
	s.True(exprValuesContainS(captured.ExpressionAttributeValues, "artisans/alice/a1/image/ua1"))
	s.True(exprValuesContainS(captured.ExpressionAttributeValues, "pending"))
	s.True(setsAttr(captured, "image_status"))
	s.True(exprValuesContainS(captured.ExpressionAttributeValues, "rejected"))
	s.True(setsAttr(captured, "image_rejection_reason"))
	s.True(exprValuesContainS(captured.ExpressionAttributeValues, "unprocessable"))
}

func (s *ArtisanRepositorySuite) TestSetImageStatus_ConditionFails_ReturnsFalseWithoutError() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{})

	ok, err := s.repo.SetImageStatus(s.T().Context(), "alice", "a1", "artisans/alice/a1/image/ua1", repository.ImageStatusPending, repository.ImageStatusApproved, nil)

	s.Require().NoError(err)
	s.False(ok)
}

func (s *ArtisanRepositorySuite) TestSetImageStatus_UpdateItemError_Propagates() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	ok, err := s.repo.SetImageStatus(s.T().Context(), "alice", "a1", "artisans/alice/a1/image/ua1", repository.ImageStatusPending, repository.ImageStatusApproved, nil)

	s.Require().Error(err)
	s.False(ok)
}
