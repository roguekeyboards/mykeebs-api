// Command cfn-resolve writes a CloudFormation template as a stack with the
// given parameters deploys it: each Fn::If replaced by the branch it picks,
// and whatever the conditions switch off removed.
package main
