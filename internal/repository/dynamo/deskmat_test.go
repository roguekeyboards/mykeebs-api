package dynamo

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/dynamo/mocks"
)

type DeskmatRepositorySuite struct {
	suite.Suite

	mockClient *mocks.MockDynamoAPI
	repo       *DeskmatRepository
}

func TestDeskmatRepositorySuite(t *testing.T) {
	suite.Run(t, new(DeskmatRepositorySuite))
}

func (s *DeskmatRepositorySuite) SetupTest() {
	s.mockClient = mocks.NewMockDynamoAPI(s.T())
	s.repo = &DeskmatRepository{client: s.mockClient, tableName: "deskmat-table"}
}

func (s *DeskmatRepositorySuite) TestList_Succeeds() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
			return len(in.ExclusiveStartKey) == 0 && *in.Limit == queryReadSize
		})).
		Return(&dynamodb.QueryOutput{
			Items: []map[string]types.AttributeValue{
				{
					"user_id": &types.AttributeValueMemberS{Value: "alice"},
					"id":      &types.AttributeValueMemberS{Value: "dm1"},
					"brand":   &types.AttributeValueMemberS{Value: "Omnitype"},
				},
			},
		}, nil)

	deskmats, next, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, 20, "")

	s.Require().NoError(err)
	s.Empty(next)
	s.Require().Len(deskmats, 1)
	s.Equal("dm1", deskmats[0].ID)
	s.Equal("Omnitype", deskmats[0].Brand)
}

func (s *DeskmatRepositorySuite) TestList_EmptyVisibilities_ReturnsEmptySliceWithoutQuerying() {
	deskmats, next, err := s.repo.List(s.T().Context(), "alice", nil, 20, "")

	s.Require().NoError(err)
	s.NotNil(deskmats)
	s.Empty(deskmats)
	s.Empty(next)
}

func (s *DeskmatRepositorySuite) TestList_EmptyResult_ReturnsEmptySliceNotNil() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.Anything).
		Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}}, nil)

	deskmats, _, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, 20, "")

	s.Require().NoError(err)
	s.NotNil(deskmats)
	s.Empty(deskmats)
}

func (s *DeskmatRepositorySuite) TestList_ReturnsEncodedCursor_WhenMorePagesExist() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.Anything).
		Return(&dynamodb.QueryOutput{
			Items: []map[string]types.AttributeValue{{
				"user_id": &types.AttributeValueMemberS{Value: "alice"},
				"id":      &types.AttributeValueMemberS{Value: "dm1"},
			}},
			LastEvaluatedKey: map[string]types.AttributeValue{
				"user_id": &types.AttributeValueMemberS{Value: "alice"},
				"id":      &types.AttributeValueMemberS{Value: "dm1"},
			},
		}, nil)

	_, next, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, 1, "")

	s.Require().NoError(err)
	s.NotEmpty(next)
}

func (s *DeskmatRepositorySuite) TestList_DecodesCursor_IntoExclusiveStartKey() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
			return len(in.ExclusiveStartKey) == 0
		})).
		Return(&dynamodb.QueryOutput{
			Items: []map[string]types.AttributeValue{{
				"user_id": &types.AttributeValueMemberS{Value: "alice"},
				"id":      &types.AttributeValueMemberS{Value: "dm1"},
			}},
			LastEvaluatedKey: map[string]types.AttributeValue{
				"user_id": &types.AttributeValueMemberS{Value: "alice"},
				"id":      &types.AttributeValueMemberS{Value: "dm1"},
			},
		}, nil).Once()

	_, cursor, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, 1, "")
	s.Require().NoError(err)

	s.mockClient.EXPECT().
		Query(mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
			key, ok := in.ExclusiveStartKey["id"].(*types.AttributeValueMemberS)
			return ok && key.Value == "dm1"
		})).
		Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}}, nil).Once()

	_, _, err = s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, 20, cursor)
	s.Require().NoError(err)
}

func (s *DeskmatRepositorySuite) TestList_InvalidCursor_ReturnsErrInvalidCursor() {
	deskmats, next, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, 20, "not-valid-base64!!")

	s.Require().ErrorIs(err, repository.ErrInvalidCursor)
	s.Nil(deskmats)
	s.Empty(next)
}

func (s *DeskmatRepositorySuite) TestList_QueryError_Propagates() {
	s.mockClient.EXPECT().
		Query(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	deskmats, next, err := s.repo.List(s.T().Context(), "alice",
		[]repository.Visibility{repository.VisibilityPublic}, 20, "")

	s.Require().Error(err)
	s.Nil(deskmats)
	s.Empty(next)
}

func (s *DeskmatRepositorySuite) TestGet_Succeeds() {
	s.mockClient.EXPECT().
		GetItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.GetItemInput) bool {
			userID, ok := in.Key["user_id"].(*types.AttributeValueMemberS)
			id, ok2 := in.Key["id"].(*types.AttributeValueMemberS)
			return ok && ok2 && userID.Value == "alice" && id.Value == "dm1"
		})).
		Return(&dynamodb.GetItemOutput{
			Item: map[string]types.AttributeValue{
				"user_id": &types.AttributeValueMemberS{Value: "alice"},
				"id":      &types.AttributeValueMemberS{Value: "dm1"},
				"brand":   &types.AttributeValueMemberS{Value: "Omnitype"},
			},
		}, nil)

	dm, err := s.repo.Get(s.T().Context(), "alice", "dm1")

	s.Require().NoError(err)
	s.Equal("dm1", dm.ID)
	s.Equal("Omnitype", dm.Brand)
}

func (s *DeskmatRepositorySuite) TestGet_NotFound_ReturnsErrNotFound() {
	s.mockClient.EXPECT().
		GetItem(mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{Item: map[string]types.AttributeValue{}}, nil)

	dm, err := s.repo.Get(s.T().Context(), "alice", "missing")

	s.Require().ErrorIs(err, repository.ErrNotFound)
	s.Nil(dm)
}

func (s *DeskmatRepositorySuite) TestGet_GetItemError_Propagates() {
	s.mockClient.EXPECT().
		GetItem(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	dm, err := s.repo.Get(s.T().Context(), "alice", "dm1")

	s.Require().Error(err)
	s.Nil(dm)
}

func (s *DeskmatRepositorySuite) TestCreate_Succeeds() {
	s.mockClient.EXPECT().
		PutItem(mock.Anything, mock.Anything).
		Return(&dynamodb.PutItemOutput{}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	dm, err := s.repo.Create(ctx, repository.Deskmat{ID: "dm1", Brand: "Omnitype"})

	s.Require().NoError(err)
	s.Equal(&repository.Deskmat{UserID: "alice", ID: "dm1", Brand: "Omnitype"}, dm)
}

func (s *DeskmatRepositorySuite) TestCreate_SeedsEmptyImageMap() {
	s.mockClient.EXPECT().
		PutItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.PutItemInput) bool {
			m, ok := in.Item["images"].(*types.AttributeValueMemberM)
			return ok && len(m.Value) == 0
		})).
		Return(&dynamodb.PutItemOutput{}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	_, err := s.repo.Create(ctx, repository.Deskmat{ID: "dm1", Brand: "Omnitype"})

	s.Require().NoError(err)
}

func (s *DeskmatRepositorySuite) TestCreate_AlreadyExists_ReturnsErrAlreadyExists() {
	s.mockClient.EXPECT().
		PutItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{})

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	dm, err := s.repo.Create(ctx, repository.Deskmat{ID: "dm1"})

	s.Require().ErrorIs(err, repository.ErrAlreadyExists)
	s.Nil(dm)
}

func (s *DeskmatRepositorySuite) TestCreate_PutItemError_Propagates() {
	s.mockClient.EXPECT().
		PutItem(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	dm, err := s.repo.Create(ctx, repository.Deskmat{ID: "dm1"})

	s.Require().Error(err)
	s.Require().NotErrorIs(err, repository.ErrAlreadyExists)
	s.Nil(dm)
}

func (s *DeskmatRepositorySuite) TestCreate_NoUserIDInContext_ReturnsError() {
	dm, err := s.repo.Create(s.T().Context(), repository.Deskmat{ID: "dm1"})

	s.Require().Error(err)
	s.Nil(dm)
}

func (s *DeskmatRepositorySuite) TestUpdate_Succeeds() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			key := in.Key["id"].(*types.AttributeValueMemberS)
			return key.Value == "dm1" &&
				strings.Contains(*in.ConditionExpression, "attribute_exists") &&
				in.ReturnValues == types.ReturnValueAllNew
		})).
		Return(&dynamodb.UpdateItemOutput{Attributes: s.updatedItem()}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	dm, err := s.repo.Update(ctx, repository.Deskmat{ID: "dm1", Brand: "Omnitype"})

	s.Require().NoError(err)
	s.Equal("Omnitype", dm.Brand)
}

func (s *DeskmatRepositorySuite) TestDeleteImage_DottedImageID_IsOneKeyNotANestedField() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			has := map[string]bool{}
			for _, n := range in.ExpressionAttributeNames {
				has[n] = true
			}
			return has["images"] && has["img1.path"] && !has["path"]
		})).
		Return(&dynamodb.UpdateItemOutput{}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	_, err := s.repo.DeleteImage(ctx, "dm1", "img1.path")

	s.Require().NoError(err)
}

func (s *DeskmatRepositorySuite) TestBracketedImageID_NeverReachesDynamo() {
	ctx := apictx.WithUserID(s.T().Context(), "alice")

	key, err := s.repo.DeleteImage(ctx, "dm1", "img1[0]")
	s.Require().NoError(err)
	s.Nil(key)
}

func (s *DeskmatRepositorySuite) TestUpdate_LeavesImagesUntouched() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			for _, name := range in.ExpressionAttributeNames {
				if name == "images" {
					return false
				}
			}
			return true
		})).
		Return(&dynamodb.UpdateItemOutput{Attributes: s.updatedItem()}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	_, err := s.repo.Update(ctx, repository.Deskmat{ID: "dm1", Brand: "Omnitype"})

	s.Require().NoError(err)
}

func (s *DeskmatRepositorySuite) TestUpdate_OmittedOptionalFields_AreRemoved() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {

			return strings.Contains(*in.UpdateExpression, "REMOVE")
		})).
		Return(&dynamodb.UpdateItemOutput{Attributes: s.updatedItem()}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	_, err := s.repo.Update(ctx, repository.Deskmat{ID: "dm1", Brand: "Omnitype"})

	s.Require().NoError(err)
}

func (s *DeskmatRepositorySuite) TestUpdate_ReturnsPersistedImages() {
	after := s.updatedItem()
	after["images"] = &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
		"img1": &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
			"path": &types.AttributeValueMemberS{Value: "deskmats/alice/kb1/images/img1"},
			"seq":  &types.AttributeValueMemberN{Value: "0"},
		}},
	}}
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(&dynamodb.UpdateItemOutput{Attributes: after}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	dm, err := s.repo.Update(ctx, repository.Deskmat{ID: "dm1", Brand: "Omnitype"})

	s.Require().NoError(err)
	s.Require().Len(dm.Images, 1)
	s.Equal(repository.DeskmatImageKey("deskmats/alice/kb1/images/img1"), dm.Images["img1"].Path)
}

func (s *DeskmatRepositorySuite) TestUpdate_ConditionFails_ReturnsErrNotFound() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{})

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	dm, err := s.repo.Update(ctx, repository.Deskmat{ID: "dm1", Brand: "Omnitype"})

	s.Require().ErrorIs(err, repository.ErrNotFound)
	s.Nil(dm)
}

func (s *DeskmatRepositorySuite) TestUpdate_UpdateItemError_Propagates() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	dm, err := s.repo.Update(ctx, repository.Deskmat{ID: "dm1"})

	s.Require().Error(err)
	s.Require().NotErrorIs(err, repository.ErrNotFound)
	s.Nil(dm)
}

func (s *DeskmatRepositorySuite) TestUpdate_NoUserIDInContext_ReturnsError() {
	dm, err := s.repo.Update(s.T().Context(), repository.Deskmat{ID: "dm1"})

	s.Require().Error(err)
	s.Nil(dm)
}

func (s *DeskmatRepositorySuite) TestDelete_Succeeds() {
	s.mockClient.EXPECT().
		DeleteItem(mock.Anything, mock.Anything).
		Return(&dynamodb.DeleteItemOutput{}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	err := s.repo.Delete(ctx, "dm1")

	s.Require().NoError(err)
}

func (s *DeskmatRepositorySuite) TestDelete_NoUserIDInContext_ReturnsError() {
	err := s.repo.Delete(s.T().Context(), "dm1")

	s.Require().Error(err)
}

func (s *DeskmatRepositorySuite) TestDelete_DeleteItemError_Propagates() {
	s.mockClient.EXPECT().
		DeleteItem(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	err := s.repo.Delete(ctx, "dm1")

	s.Require().Error(err)
}

func (s *DeskmatRepositorySuite) updatedItem() map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"user_id": &types.AttributeValueMemberS{Value: "alice"},
		"id":      &types.AttributeValueMemberS{Value: "dm1"},
		"brand":   &types.AttributeValueMemberS{Value: "Omnitype"},
	}
}

func (s *DeskmatRepositorySuite) TestAddImage_Succeeds_SetsMonotonicSeq() {
	before := time.Now().UnixNano()
	var captured *dynamodb.UpdateItemInput
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			captured = in
			return strings.Contains(*in.ConditionExpression, "attribute_exists") &&
				strings.Contains(*in.ConditionExpression, "attribute_not_exists") &&
				strings.Contains(*in.ConditionExpression, "size (") &&
				in.ReturnValuesOnConditionCheckFailure == types.ReturnValuesOnConditionCheckFailureAllOld
		})).
		Return(&dynamodb.UpdateItemOutput{}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	err := s.repo.AddImage(ctx, "dm1", repository.DeskmatImage{ImageID: "img2", Path: "deskmats/alice/kb1/images/img2"})
	s.Require().NoError(err)

	var entry *types.AttributeValueMemberM
	for _, v := range captured.ExpressionAttributeValues {
		if m, ok := v.(*types.AttributeValueMemberM); ok {
			entry = m
		}
	}
	s.Require().NotNil(entry)
	seq, convErr := strconv.ParseInt(entry.Value["seq"].(*types.AttributeValueMemberN).Value, 10, 64)
	s.Require().NoError(convErr)
	s.GreaterOrEqual(seq, before)
	s.LessOrEqual(seq, time.Now().UnixNano())
	s.Equal("pending", entry.Value["status"].(*types.AttributeValueMemberS).Value)
}

func (s *DeskmatRepositorySuite) TestAddImage_ParentDeskmatNotFound_ReturnsErrNotFound() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{})

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	err := s.repo.AddImage(ctx, "dm1", repository.DeskmatImage{ImageID: "img1", Path: "p"})

	s.Require().ErrorIs(err, repository.ErrNotFound)
}

func (s *DeskmatRepositorySuite) TestAddImage_DuplicateImageID_ReturnsError() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{Item: s.storedDeskmat().Item})

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	err := s.repo.AddImage(ctx, "dm1", repository.DeskmatImage{ImageID: "img1", Path: "p2"})

	s.Require().ErrorIs(err, errDuplicateDeskmatImageID)
}

func (s *DeskmatRepositorySuite) TestAddImage_AtImageLimit_ReturnsErrImageLimitReached() {
	full := map[string]types.AttributeValue{}
	for i := range repository.MaxImagesPerItem {
		full[fmt.Sprintf("img%d", i)] = &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{}}
	}
	item := s.storedDeskmat().Item
	item["images"] = &types.AttributeValueMemberM{Value: full}
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{Item: item})

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	err := s.repo.AddImage(ctx, "dm1", repository.DeskmatImage{ImageID: "new", Path: "p"})

	s.Require().ErrorIs(err, repository.ErrImageLimitReached)
}

func (s *DeskmatRepositorySuite) TestAddImage_UpdateItemError_Propagates() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	err := s.repo.AddImage(ctx, "dm1", repository.DeskmatImage{ImageID: "img1", Path: "p"})

	s.Require().Error(err)
}

func (s *DeskmatRepositorySuite) TestAddImage_EmptyImageID_ReturnsError() {
	err := s.repo.AddImage(apictx.WithUserID(s.T().Context(), "alice"), "dm1", repository.DeskmatImage{Path: "p"})

	s.Require().Error(err)
}

func (s *DeskmatRepositorySuite) TestAddImage_NoUserIDInContext_ReturnsError() {
	err := s.repo.AddImage(s.T().Context(), "dm1", repository.DeskmatImage{ImageID: "img1", Path: "p"})

	s.Require().Error(err)
}

func (s *DeskmatRepositorySuite) TestDeleteImage_Succeeds() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			return strings.Contains(*in.UpdateExpression, "REMOVE") &&
				in.ReturnValues == types.ReturnValueAllOld
		})).
		Return(&dynamodb.UpdateItemOutput{Attributes: map[string]types.AttributeValue{
			"images": &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
				"img1": &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
					"path": &types.AttributeValueMemberS{Value: "deskmats/alice/kb1/images/img1"},
					"seq":  &types.AttributeValueMemberN{Value: "0"},
				}},
			}},
		}}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	removed, err := s.repo.DeleteImage(ctx, "dm1", "img1")

	s.Require().NoError(err)
	s.Require().NotNil(removed)
	s.Equal(repository.DeskmatImageKey("deskmats/alice/kb1/images/img1"), *removed)
}

func (s *DeskmatRepositorySuite) TestDeleteImage_ImageAlreadyAbsent_ReturnsNilWithoutError() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{})
	s.mockClient.EXPECT().
		GetItem(mock.Anything, mock.Anything).
		Return(s.storedDeskmat(), nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	removed, err := s.repo.DeleteImage(ctx, "dm1", "missing")

	s.Require().NoError(err)
	s.Nil(removed)
}

func (s *DeskmatRepositorySuite) TestDeleteImage_ParentDeskmatNotFound_ReturnsErrNotFound() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{})
	s.mockClient.EXPECT().
		GetItem(mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{Item: map[string]types.AttributeValue{}}, nil)

	ctx := apictx.WithUserID(s.T().Context(), "alice")
	removed, err := s.repo.DeleteImage(ctx, "dm1", "img1")

	s.Require().ErrorIs(err, repository.ErrNotFound)
	s.Nil(removed)
}

func (s *DeskmatRepositorySuite) TestDeleteImage_NoUserIDInContext_ReturnsError() {
	removed, err := s.repo.DeleteImage(s.T().Context(), "dm1", "img1")

	s.Require().Error(err)
	s.Nil(removed)
}

func (s *DeskmatRepositorySuite) storedDeskmat() *dynamodb.GetItemOutput {
	return &dynamodb.GetItemOutput{Item: map[string]types.AttributeValue{
		"user_id": &types.AttributeValueMemberS{Value: "alice"},
		"id":      &types.AttributeValueMemberS{Value: "dm1"},
		"brand":   &types.AttributeValueMemberS{Value: "Omnitype"},
	}}
}

func (s *DeskmatRepositorySuite) TestSetImageStatus_ConditionedOnPathAndStatus() {
	var captured *dynamodb.UpdateItemInput
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			captured = in
			return true
		})).
		Return(&dynamodb.UpdateItemOutput{}, nil)

	reason := "unprocessable"
	ok, err := s.repo.SetImageStatus(s.T().Context(), "alice", "dm1", "img1", "deskmats/alice/kb1/images/img1", repository.ImageStatusPending, repository.ImageStatusRejected, &reason)

	s.Require().NoError(err)
	s.True(ok)
	s.Equal("alice", captured.Key["user_id"].(*types.AttributeValueMemberS).Value)
	s.Equal("dm1", captured.Key["id"].(*types.AttributeValueMemberS).Value)
	s.True(names(captured.ExpressionAttributeNames, "images", "img1", "path", "status"))
	s.True(exprValuesContainS(captured.ExpressionAttributeValues, "deskmats/alice/kb1/images/img1"))
	s.True(exprValuesContainS(captured.ExpressionAttributeValues, "pending"))
	s.NotContains(*captured.ConditionExpression, "attribute_not_exists", "only approved may match a missing status")
	s.True(setsAttr(captured, "status"))
	s.True(exprValuesContainS(captured.ExpressionAttributeValues, "rejected"))
	s.True(setsAttr(captured, "rejection_reason"))
	s.True(exprValuesContainS(captured.ExpressionAttributeValues, "unprocessable"))
}

func (s *DeskmatRepositorySuite) TestSetImageStatus_NoReason_RemovesRejectionReason() {
	var captured *dynamodb.UpdateItemInput
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			captured = in
			return true
		})).
		Return(&dynamodb.UpdateItemOutput{}, nil)

	ok, err := s.repo.SetImageStatus(s.T().Context(), "alice", "dm1", "img1", "deskmats/alice/kb1/images/img1", repository.ImageStatusRejected, repository.ImageStatusApproved, nil)

	s.Require().NoError(err)
	s.True(ok)
	s.True(removesAttr(captured, "rejection_reason"))
}

func (s *DeskmatRepositorySuite) TestSetImageStatus_ConditionFails_ReturnsFalseWithoutError() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, &types.ConditionalCheckFailedException{})

	ok, err := s.repo.SetImageStatus(s.T().Context(), "alice", "dm1", "img1", "deskmats/alice/kb1/images/img1", repository.ImageStatusPending, repository.ImageStatusApproved, nil)

	s.Require().NoError(err)
	s.False(ok)
}

func (s *DeskmatRepositorySuite) TestSetImageStatus_UpdateItemError_Propagates() {
	s.mockClient.EXPECT().
		UpdateItem(mock.Anything, mock.Anything).
		Return(nil, errors.New("dynamodb: throttled"))

	ok, err := s.repo.SetImageStatus(s.T().Context(), "alice", "dm1", "img1", "deskmats/alice/kb1/images/img1", repository.ImageStatusPending, repository.ImageStatusApproved, nil)

	s.Require().Error(err)
	s.False(ok)
}
