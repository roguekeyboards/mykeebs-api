// Command mykeebs-moderation reviews and overrides image moderation in one
// stack with the operator's AWS credentials: list and review rejections,
// view, approve or take down an image, pause or resume moderation, and list
// or redrive the dead-letter queue. Status writes go through
// [github.com/roguekeyboards/mykeebs-api/internal/moderation].
package main
