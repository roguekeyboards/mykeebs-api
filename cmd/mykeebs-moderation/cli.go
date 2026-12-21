package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	"github.com/roguekeyboards/mykeebs-api/internal/moderation"
)

const viewURLLifetime = 5 * time.Minute

// CLI is the mykeebs-moderation command tree, parsed by Kong.
type CLI struct {
	Stack  string `required:"" help:"CloudFormation stack name, e.g. mykeebs-api-dev-jay."`
	Region string `env:"AWS_REGION" help:"AWS region of the stack."`

	Rejections RejectionsCmd `cmd:"" help:"List rejections awaiting review; with --all, every rejection and takedown and how it was reviewed."`
	View       ViewCmd       `cmd:"" help:"Open an image in the browser, whatever its status."`
	Uphold     UpholdCmd     `cmd:"" help:"Record that a rejection was reviewed and stands. The image stays rejected and still expires."`
	Approve    ApproveCmd    `cmd:"" help:"Override a rejection: mark the image approved and stop it expiring."`
	Pause      PauseCmd      `cmd:"" help:"Stop moderating new uploads: they stay pending, and their events retry for up to 6 hours."`
	Resume     ResumeCmd     `cmd:"" help:"Start moderating again, and report the dead-letter queue's size."`
	DLQ        DLQCmd        `cmd:"" name:"dlq" help:"List the events the moderation function failed on, without removing them."`
	Redrive    RedriveCmd    `cmd:"" help:"Rerun the moderation function on dead-lettered events, removing each that succeeds. Stops at the first failure."`
	Reject     RejectCmd     `cmd:"" help:"Take down an approved image: mark it rejected and move its file to the uploads bucket, which deletes it after the stack's UploadExpirationDays."`
	SyncPublic SyncPublicCmd `cmd:"" name:"sync-public" help:"Sync every item's unsigned public image copies with its visibility and moderation."`
}

// RejectionsCmd lists rejections from the moderation function's logs.
type RejectionsCmd struct {
	Since string `help:"How far back to look: a number of days (7d) or a Go duration (12h). Defaults to the stack's UploadExpirationDays plus a day, at most 60d."`
	All   bool   `help:"Also list reviewed rejections and takedowns, with how each was reviewed."`
}

func (c *RejectionsCmd) Run(ctx context.Context, st *stack) error {
	if c.Since == "" {
		c.Since = defaultSince(st.expiryDays)
	}
	since, err := parseSince(c.Since)
	if err != nil {
		return err
	}
	rs, truncated, err := moderation.Rejections(ctx, cloudwatchlogs.NewFromConfig(st.cfg), st.images, st.logGroup, time.Now().Add(-since), c.All)
	if err != nil {
		return err
	}
	if len(rs) == 0 {
		if c.All {
			fmt.Printf("No rejections in the last %s.\n", c.Since)
		} else {
			fmt.Printf("No rejections awaiting review in the last %s.\n", c.Since)
		}
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	header := "TIME\tENTITY\tOWNER\tREASON\tCONFIDENCE\tKEY"
	if c.All {
		header = "TIME\tENTITY\tOWNER\tREASON\tCONFIDENCE\tREVIEW\tKEY"
	}
	_, _ = fmt.Fprintln(w, header)
	for _, r := range rs {
		ref, _ := imagekey.Parse(r.Key)
		confidence := "-"
		if r.Confidence > 0 {
			confidence = strconv.FormatFloat(float64(r.Confidence), 'f', 1, 32)
		}
		row := []string{r.Time.Local().Format(time.DateTime), string(ref.Entity), ref.OwnerID, r.Reason, confidence}
		if c.All {
			row = append(row, reviewColumn(r))
		}
		_, _ = fmt.Fprintln(w, strings.Join(append(row, r.Key), "\t"))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if truncated {
		fmt.Printf("The query hit its %d-line limit, so older rejections may be missing; narrow --since to see them.\n", moderation.RejectionsLimit)
	}
	return nil
}

func reviewColumn(r moderation.Rejection) string {
	switch {
	case r.Review == nil:
		return "awaiting review"
	case r.Manual && r.Review.Action == moderation.ActionRejected:
		return "takedown"
	case r.Manual:
		return "takedown, then " + r.Review.Action + " " + r.Review.Time.Local().Format(time.DateTime)
	case r.Review.Action == moderation.ActionRejected:
		return "takedown (" + r.Review.Reason + ") " + r.Review.Time.Local().Format(time.DateTime)
	}
	return r.Review.Action + " " + r.Review.Time.Local().Format(time.DateTime)
}

// logRetention must match ModerateFunctionLogGroup's RetentionInDays in template.yaml.
const logRetention = 60 * 24 * time.Hour

// defaultSince adds a day, since the lifecycle rule deletes at the first
// midnight UTC after expiryDays.
func defaultSince(expiryDays int) string {
	return fmt.Sprintf("%dd", min(expiryDays+1, int(logRetention/(24*time.Hour))))
}

func parseSince(s string) (time.Duration, error) {
	var d time.Duration
	if days, ok := strings.CutSuffix(s, "d"); ok {
		n, err := strconv.Atoi(days)
		if err != nil || n <= 0 || n > int(logRetention/(24*time.Hour)) {
			return 0, fmt.Errorf("invalid --since %q: want 1d to 60d, or a duration", s)
		}
		d = time.Duration(n) * 24 * time.Hour
	} else {
		var err error
		if d, err = time.ParseDuration(s); err != nil || d <= 0 {
			return 0, fmt.Errorf("invalid --since %q: want 1d to 60d, or a duration", s)
		}
	}
	if d > logRetention {
		return 0, fmt.Errorf("invalid --since %q: decision logs are kept 60 days", s)
	}
	return d, nil
}

// ViewCmd presigns a short-lived GET for an image with the operator's
// credentials, which works even for a rejected image the API won't serve.
type ViewCmd struct {
	Key string `arg:"" help:"The image's object key, or any link to it."`
}

func (c *ViewCmd) Run(ctx context.Context, st *stack) error {
	key, err := keyArg(c.Key, st.buckets.Images)
	if err != nil {
		return err
	}
	client := s3.NewFromConfig(st.cfg)
	bucket, err := fileBucket(ctx, client, st.buckets, key)
	if err != nil {
		return err
	}
	req, err := s3.NewPresignClient(client).PresignGetObject(ctx,
		&s3.GetObjectInput{Bucket: &bucket, Key: &key},
		s3.WithPresignExpires(viewURLLifetime))
	if err != nil {
		return fmt.Errorf("presigning %q: %w", key, err)
	}
	fmt.Printf("Opening the image in your browser. The link works for %s:\n%s\n", viewURLLifetime, req.URL)
	openBrowser(ctx, req.URL)
	return nil
}

func fileBucket(ctx context.Context, client *s3.Client, buckets moderation.Buckets, key string) (string, error) {
	for _, bucket := range []string{buckets.Images, buckets.Uploads} {
		_, err := client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &bucket, Key: &key})
		if _, ok := errors.AsType[*s3types.NotFound](err); ok {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("reading %q in %s: %w", key, bucket, err)
		}
		return bucket, nil
	}
	return "", fmt.Errorf("%q is in neither bucket", key)
}

// UpholdCmd records that a rejection stands.
type UpholdCmd struct {
	Key string `arg:"" help:"The rejected image's object key, or any link to it."`
}

func (c *UpholdCmd) Run(ctx context.Context, st *stack) error {
	key, err := keyArg(c.Key, st.buckets.Images)
	if err != nil {
		return err
	}
	if err := st.overrides().Uphold(ctx, key); err != nil {
		return err
	}
	fmt.Printf("Upheld the rejection of %s.\n", key)
	return nil
}

// ApproveCmd overrides a rejection.
type ApproveCmd struct {
	Key string `arg:"" help:"The rejected image's object key, or any link to it."`
}

func (c *ApproveCmd) Run(ctx context.Context, st *stack) error {
	key, err := keyArg(c.Key, st.buckets.Images)
	if err != nil {
		return err
	}
	already, restored, err := st.overrides().Approve(ctx, key)
	if err != nil {
		return err
	}
	switch {
	case already && restored:
		fmt.Printf("%s was already approved; put its file back.\n", key)
		return nil
	case already:
		fmt.Printf("%s was already approved; nothing changed.\n", key)
		return nil
	}
	fmt.Printf("Approved %s.\n", key)
	return nil
}

// RejectCmd takes down an approved image.
type RejectCmd struct {
	Key    string `arg:"" help:"The approved image's object key, or any link to it."`
	Reason string `arg:"" optional:"" default:"manual" help:"Rejection reason the owner sees."`
}

func (c *RejectCmd) Run(ctx context.Context, st *stack) error {
	key, err := keyArg(c.Key, st.buckets.Images)
	if err != nil {
		return err
	}
	overrides := st.overrides()
	already, gone, err := overrides.Reject(ctx, key, c.Reason)
	if err != nil {
		return err
	}
	switch {
	case already:
		fmt.Printf("%s was already rejected, so nothing was recorded and its reason wasn't changed. To clear a rejection awaiting review, use uphold.\n", key)
	case gone:
		fmt.Printf("Rejected %s (%s). Its file is already gone.\n", key, c.Reason)
	default:
		fmt.Printf("Rejected %s (%s). Links already handed out stop working within seconds, except in a browser that has already loaded the image.\n", key, c.Reason)
	}

	copies, err := overrides.RejectCopies(ctx, key, c.Reason)
	for _, k := range copies {
		fmt.Printf("Also rejected %s, a copy made by splitting the switch.\n", k)
	}
	return err
}

// SyncPublicCmd syncs every item's public image copies.
type SyncPublicCmd struct{}

func (c *SyncPublicCmd) Run(ctx context.Context, st *stack) error {
	n := 0
	skipped, err := st.publisher().SyncAll(ctx, func(imagepublish.Item) { n++ })
	for _, key := range skipped {
		fmt.Printf("Skipped %s: it isn't an image key.\n", key)
	}
	if m, ok := errors.AsType[*imagepublish.MissingFilesError](err); ok {
		for _, key := range m.Keys {
			fmt.Printf("Skipped %s: it's approved but its file is missing.\n", key)
		}
		return fmt.Errorf("synced %d item(s), skipping %d approved image(s) with no file", n, len(m.Keys))
	}
	if err != nil {
		return fmt.Errorf("stopped after %d item(s): %w", n, err)
	}
	fmt.Printf("Synced the public copies of %d item(s).\n", n)
	return nil
}

// keyArg accepts an object key or any link to it, expired or not.
func keyArg(arg, bucket string) (string, error) {
	if !strings.HasPrefix(arg, "https://") && !strings.HasPrefix(arg, "http://") {
		return arg, nil
	}
	u, err := url.Parse(arg)
	if err != nil {
		return "", fmt.Errorf("invalid image link %q: %w", arg, err)
	}
	key := strings.TrimPrefix(u.Path, "/")
	return strings.TrimPrefix(key, bucket+"/"), nil
}

// PauseCmd sets the moderation function's reserved concurrency to 0.
// template.yaml doesn't set it, so a deploy doesn't undo a pause.
type PauseCmd struct{}

func (c *PauseCmd) Run(ctx context.Context, st *stack) error {
	_, err := lambda.NewFromConfig(st.cfg).PutFunctionConcurrency(ctx, &lambda.PutFunctionConcurrencyInput{
		FunctionName:                 &st.function,
		ReservedConcurrentExecutions: aws.Int32(0),
	})
	if err != nil {
		return fmt.Errorf("pausing %s: %w", st.function, err)
	}
	fmt.Println("Paused. New uploads stay pending; their events retry for up to 6 hours, so resume within that to catch up without a redrive.")
	return nil
}

// ResumeCmd removes the moderation function's reserved concurrency.
type ResumeCmd struct{}

func (c *ResumeCmd) Run(ctx context.Context, st *stack) error {
	_, err := lambda.NewFromConfig(st.cfg).DeleteFunctionConcurrency(ctx, &lambda.DeleteFunctionConcurrencyInput{
		FunctionName: &st.function,
	})
	if err != nil {
		return fmt.Errorf("resuming %s: %w", st.function, err)
	}
	fmt.Print("Resumed.")
	n, err := st.dlq().Count(ctx)
	if err != nil {
		fmt.Println()
		return err
	}
	fmt.Printf(" The dead-letter queue holds %d event(s)", n)
	if n > 0 {
		fmt.Print("; list them with moderation-dlq and rerun them with moderation-redrive")
	}
	fmt.Println(".")
	return nil
}

// DLQCmd lists the dead-letter queue.
type DLQCmd struct{}

func (c *DLQCmd) Run(ctx context.Context, st *stack) error {
	evs, err := st.dlq().List(ctx)
	if err != nil {
		return err
	}
	if len(evs) == 0 {
		fmt.Println("The dead-letter queue is empty.")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "TIME\tCONDITION\tATTEMPTS\tKEY\tERROR")
	for _, ev := range evs {
		for _, key := range ev.Keys {
			_, _ = fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\n",
				ev.Time.Local().Format(time.DateTime), ev.Condition, ev.Attempts, key, ev.Error)
		}
	}
	return w.Flush()
}

// RedriveCmd reruns dead-lettered events.
type RedriveCmd struct {
	Key string `help:"Only redrive the event for this image key, or a link to it."`
}

func (c *RedriveCmd) Run(ctx context.Context, st *stack) error {
	key := ""
	if c.Key != "" {
		var err error
		if key, err = keyArg(c.Key, st.buckets.Images); err != nil {
			return err
		}
	}
	n := 0
	err := st.dlq().Redrive(ctx, key, func(ev moderation.FailedEvent) {
		n++
		fmt.Printf("Redrove %s.\n", strings.Join(ev.Keys, ", "))
	})
	if err != nil {
		return fmt.Errorf("stopped after %d: %w", n, err)
	}
	if n == 0 {
		fmt.Println("Nothing to redrive.")
	}
	return nil
}

func openBrowser(ctx context.Context, url string) {
	var name string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		name, args = "open", []string{url}
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	default:
		name, args = "xdg-open", []string{url}
	}
	_ = exec.CommandContext(ctx, name, args...).Start() //nolint:gosec // fixed launcher, our own URL.
}
