// Package moderation runs the operator CLI's takedown for specs.
package moderation

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
)

// Reject takes down the image at key by running the operator CLI's reject
// against the stack under test, as an operator would.
func Reject(ctx context.Context, key, reason string) error {
	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = os.Getenv("AWS_DEFAULT_REGION")
	}
	args := []string{"run", "./cmd/mykeebs-moderation", "--stack", support.StackName()}
	if region != "" {
		args = append(args, "--region", region)
	}
	args = append(args, "reject", key, reason)
	cmd := exec.CommandContext(ctx, "go", args...) //nolint:gosec // test-controlled arguments
	cmd.Dir = support.RepoRoot()
	cmd.Env = os.Environ()
	if endpoint := support.AWSEndpointURL(); endpoint != "" {
		cmd.Env = append(cmd.Env, "AWS_ENDPOINT_URL="+endpoint)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("mykeebs-moderation reject: %w: %s", err, out)
	}
	return nil
}
