package main

import (
	"testing"

	"github.com/stretchr/testify/suite"
	"go.yaml.in/yaml/v4"
)

type ResolveSuite struct {
	suite.Suite
}

func TestResolveSuite(t *testing.T) {
	suite.Run(t, new(ResolveSuite))
}

func (s *ResolveSuite) resolved(template string, params map[string]string) map[string]any {
	out, err := resolve([]byte(template), params)
	s.Require().NoError(err)
	var doc map[string]any
	s.Require().NoError(yaml.Unmarshal(out, &doc))
	return doc
}

const policyTemplate = `
Parameters:
  Environment:
    Type: String
    Default: dev
Conditions:
  IsCI: !Equals [!Ref Environment, ci]
  IsProd: !Equals [!Ref Environment, prod]
Resources:
  Role:
    Type: AWS::IAM::Role
    Properties:
      Statements:
        - Sid: Shared
          Action: s3:GetObject
          Condition:
            StringEquals:
              aws:SourceAccount: "123"
        - !If
          - IsCI
          - Sid: CIOnly
            Action: s3:PutObject
          - !Ref AWS::NoValue
      Description: !If [IsProd, prod role, other role]
`

func (s *ResolveSuite) statements(doc map[string]any) []any {
	return doc["Resources"].(map[string]any)["Role"].(map[string]any)["Properties"].(map[string]any)["Statements"].([]any)
}

func (s *ResolveSuite) TestFalseBranchOfNoValue_RemovesTheListItem() {
	doc := s.resolved(policyTemplate, map[string]string{"Environment": "prod"})

	s.Len(s.statements(doc), 1)
	s.Equal("prod role", doc["Resources"].(map[string]any)["Role"].(map[string]any)["Properties"].(map[string]any)["Description"])
}

func (s *ResolveSuite) TestTrueBranch_ReplacesTheIf() {
	doc := s.resolved(policyTemplate, map[string]string{"Environment": "ci"})

	s.Equal(map[string]any{"Sid": "CIOnly", "Action": "s3:PutObject"}, s.statements(doc)[1])
	s.Equal("other role", doc["Resources"].(map[string]any)["Role"].(map[string]any)["Properties"].(map[string]any)["Description"])
}

func (s *ResolveSuite) TestMissingParameter_UsesItsDefault() {
	doc := s.resolved(policyTemplate, nil)

	s.Len(s.statements(doc), 1)
	s.Equal("other role", doc["Resources"].(map[string]any)["Role"].(map[string]any)["Properties"].(map[string]any)["Description"])
}

func (s *ResolveSuite) TestPolicyConditionKeys_Untouched() {
	doc := s.resolved(policyTemplate, map[string]string{"Environment": "prod"})

	s.Equal(map[string]any{"StringEquals": map[string]any{"aws:SourceAccount": "123"}}, s.statements(doc)[0].(map[string]any)["Condition"])
}

func (s *ResolveSuite) TestConditionsSection_Removed() {
	doc := s.resolved(policyTemplate, map[string]string{"Environment": "prod"})

	s.NotContains(doc, "Conditions")
}

func (s *ResolveSuite) TestChangeOnlyInAnotherAccountsBranch_ResolvesTheSame() {
	changed := `
Parameters:
  Environment:
    Type: String
Conditions:
  IsCI: !Equals [!Ref Environment, ci]
Resources:
  Role:
    Type: AWS::IAM::Role
    Properties:
      Statements:
        - !If
          - IsCI
          - Sid: CIOnly
            Action: [s3:PutObject, s3:PutObjectTagging]
          - !Ref AWS::NoValue
`
	original := `
Parameters:
  Environment:
    Type: String
Conditions:
  IsCI: !Equals [!Ref Environment, ci]
Resources:
  Role:
    Type: AWS::IAM::Role
    Properties:
      Statements:
        - !If
          - IsCI
          - Sid: CIOnly
            Action: [s3:PutObject]
          - !Ref AWS::NoValue
`
	prod := map[string]string{"Environment": "prod"}
	a, err := resolve([]byte(changed), prod)
	s.Require().NoError(err)
	b, err := resolve([]byte(original), prod)
	s.Require().NoError(err)
	s.Equal(string(b), string(a))

	ci := map[string]string{"Environment": "ci"}
	a, err = resolve([]byte(changed), ci)
	s.Require().NoError(err)
	b, err = resolve([]byte(original), ci)
	s.Require().NoError(err)
	s.NotEqual(string(b), string(a))
}

func (s *ResolveSuite) TestResourceAndOutputConditions() {
	template := `
Parameters:
  Environment:
    Type: String
Conditions:
  IsProd: !Equals [!Ref Environment, prod]
Resources:
  Always:
    Type: AWS::SNS::Topic
  ProdOnly:
    Type: AWS::SNS::Topic
    Condition: IsProd
Outputs:
  ProdOutput:
    Condition: IsProd
    Value: x
`
	dev := s.resolved(template, map[string]string{"Environment": "dev"})
	s.Equal(map[string]any{"Always": map[string]any{"Type": "AWS::SNS::Topic"}}, dev["Resources"])
	s.Empty(dev["Outputs"])

	prod := s.resolved(template, map[string]string{"Environment": "prod"})
	s.Equal(map[string]any{"Type": "AWS::SNS::Topic"}, prod["Resources"].(map[string]any)["ProdOnly"])
	s.Equal(map[string]any{"Value": "x"}, prod["Outputs"].(map[string]any)["ProdOutput"])
}

func (s *ResolveSuite) TestNoValueAsAMapValue_RemovesTheKey() {
	template := `
Parameters:
  Name:
    Type: String
    Default: ''
Conditions:
  HasName: !Not [!Equals [!Ref Name, '']]
Resources:
  Topic:
    Type: AWS::SNS::Topic
    Properties:
      TopicName: !If [HasName, !Ref Name, !Ref AWS::NoValue]
`
	doc := s.resolved(template, nil)

	s.NotContains(doc["Resources"].(map[string]any)["Topic"].(map[string]any)["Properties"], "TopicName")
}

func (s *ResolveSuite) TestLongFormsAndCombinators() {
	template := `
Parameters:
  A:
    Type: String
  B:
    Type: String
Conditions:
  AIsX: {"Fn::Equals": [{"Ref": A}, x]}
  BIsY: !Equals [!Ref B, y]
  Both: !And [!Condition AIsX, {"Condition": BIsY}]
  Either: {"Fn::Or": [!Condition AIsX, !Condition BIsY]}
Resources:
  Topic:
    Type: AWS::SNS::Topic
    Properties:
      Both: {"Fn::If": [Both, yes, no]}
      Either: !If [Either, yes, no]
`
	props := func(a, b string) map[string]any {
		doc := s.resolved(template, map[string]string{"A": a, "B": b})
		return doc["Resources"].(map[string]any)["Topic"].(map[string]any)["Properties"].(map[string]any)
	}

	s.Equal(map[string]any{"Both": "yes", "Either": "yes"}, props("x", "y"))
	s.Equal(map[string]any{"Both": "no", "Either": "yes"}, props("x", "n"))
	s.Equal(map[string]any{"Both": "no", "Either": "no"}, props("n", "n"))
}

func (s *ResolveSuite) TestUnknownCondition_Errors() {
	_, err := resolve([]byte(`
Resources:
  Topic:
    Type: AWS::SNS::Topic
    Properties:
      TopicName: !If [Missing, a, b]
`), nil)

	s.Require().ErrorContains(err, `no condition named "Missing"`)
}

func (s *ResolveSuite) TestParameterWithoutAValue_Errors() {
	_, err := resolve([]byte(`
Parameters:
  Environment:
    Type: String
Conditions:
  IsCI: !Equals [!Ref Environment, ci]
Resources:
  Topic:
    Type: AWS::SNS::Topic
    Properties:
      TopicName: !If [IsCI, a, b]
`), nil)

	s.Require().ErrorContains(err, `no value for parameter "Environment"`)
}

func (s *ResolveSuite) TestSelfReferringCondition_Errors() {
	_, err := resolve([]byte(`
Conditions:
  Loop: !Not [!Condition Loop]
Resources:
  Topic:
    Type: AWS::SNS::Topic
    Condition: Loop
`), nil)

	s.Require().ErrorContains(err, "refers to itself")
}
