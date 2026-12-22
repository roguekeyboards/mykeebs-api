package dynamo

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/dynamo/mocks"
)

type ImageOrderSuite struct {
	suite.Suite

	reorder func(client dynamoAPI) func(ctx context.Context, id string, imageIDs []string) error
}

func TestImageOrderSuite(t *testing.T) {
	for name, reorder := range map[string]func(client dynamoAPI) func(context.Context, string, []string) error{
		"keyboard": func(c dynamoAPI) func(context.Context, string, []string) error {
			return (&KeyboardRepository{client: c, tableName: "images-table"}).ReorderImages
		},
		"build": func(c dynamoAPI) func(context.Context, string, []string) error {
			return (&BuildRepository{client: c, tableName: "images-table"}).ReorderImages
		},
		"deskmat": func(c dynamoAPI) func(context.Context, string, []string) error {
			return (&DeskmatRepository{client: c, tableName: "images-table"}).ReorderImages
		},
	} {
		t.Run(name, func(t *testing.T) {
			suite.Run(t, &ImageOrderSuite{reorder: reorder})
		})
	}
}

func (s *ImageOrderSuite) aliceCtx() context.Context {
	return apictx.WithUserID(s.T().Context(), "alice")
}

func (s *ImageOrderSuite) TestNumbersImagesInOrder() {
	client := mocks.NewMockDynamoAPI(s.T())
	var captured *dynamodb.UpdateItemInput
	client.EXPECT().
		UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			captured = in
			return true
		})).
		Return(&dynamodb.UpdateItemOutput{}, nil)

	s.Require().NoError(s.reorder(client)(s.aliceCtx(), "item1", []string{"c", "a", "b"}))

	s.Equal("images-table", *captured.TableName)
	s.Equal("alice", captured.Key["user_id"].(*types.AttributeValueMemberS).Value)
	s.Equal("item1", captured.Key["id"].(*types.AttributeValueMemberS).Value)

	seqs := map[string]string{}
	for _, m := range regexp.MustCompile(`(#\d+)\.(#\d+)\.(#\d+) = (:\d+)`).FindAllStringSubmatch(*captured.UpdateExpression, -1) {
		s.Equal("images", captured.ExpressionAttributeNames[m[1]])
		s.Equal("seq", captured.ExpressionAttributeNames[m[3]])
		seqs[captured.ExpressionAttributeNames[m[2]]] = captured.ExpressionAttributeValues[m[4]].(*types.AttributeValueMemberN).Value
	}
	s.Equal(map[string]string{"c": "0", "a": "1", "b": "2"}, seqs)

	required := []string{}
	for _, m := range regexp.MustCompile(`attribute_exists \(#\d+\.(#\d+)\)`).FindAllStringSubmatch(*captured.ConditionExpression, -1) {
		required = append(required, captured.ExpressionAttributeNames[m[1]])
	}
	s.ElementsMatch([]string{"a", "b", "c"}, required)

	size := regexp.MustCompile(`size \((#\d+)\) = (:\d+)`).FindStringSubmatch(*captured.ConditionExpression)
	s.Require().NotNil(size)
	s.Equal("images", captured.ExpressionAttributeNames[size[1]])
	s.Equal("3", captured.ExpressionAttributeValues[size[2]].(*types.AttributeValueMemberN).Value)
}

func (s *ImageOrderSuite) TestFailures() {
	stored := map[string]types.AttributeValue{"id": &types.AttributeValueMemberS{Value: "item1"}}
	throttled := errors.New("dynamodb: throttled")

	for name, tc := range map[string]struct{ err, want error }{
		"item missing":   {&types.ConditionalCheckFailedException{}, repository.ErrNotFound},
		"images changed": {&types.ConditionalCheckFailedException{Item: stored}, repository.ErrMutationConflict},
		"dynamo error":   {throttled, throttled},
	} {
		client := mocks.NewMockDynamoAPI(s.T())
		client.EXPECT().UpdateItem(mock.Anything, mock.Anything).Return(nil, tc.err)

		s.Require().ErrorIs(s.reorder(client)(s.aliceCtx(), "item1", []string{"a"}), tc.want, name)
	}
}

func (s *ImageOrderSuite) TestIDThatCannotBeStored_IsConflictWithoutACall() {
	err := s.reorder(mocks.NewMockDynamoAPI(s.T()))(s.aliceCtx(), "item1", []string{"a[0]"})

	s.ErrorIs(err, repository.ErrMutationConflict)
}

func (s *ImageOrderSuite) TestNoUserIDInContext_ReturnsError() {
	err := s.reorder(mocks.NewMockDynamoAPI(s.T()))(s.T().Context(), "item1", []string{"a"})

	s.ErrorIs(err, repository.ErrNoUserID)
}
