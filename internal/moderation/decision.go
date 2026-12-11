package moderation

import (
	"log/slog"
	"math"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rekognition/types"
)

// categories is Rekognition's top-level moderation taxonomy. AWS renames
// categories between models, so a name outside it is logged.
var categories = map[string]bool{
	"Explicit": true,
	"Non-Explicit Nudity of Intimate parts and Kissing": true,
	"Swimwear or Underwear":                             true,
	"Violence":                                          true,
	"Visually Disturbing":                               true,
	"Drugs & Tobacco":                                   true,
	"Alcohol":                                           true,
	"Rude Gestures":                                     true,
	"Gambling":                                          true,
	"Hate Symbols":                                      true,
}

// thresholds is the minimum confidence at which a label under each
// top-level category rejects an image. Categories not listed never do.
var thresholds = map[string]float32{
	"Explicit":            80,
	"Violence":            80,
	"Visually Disturbing": 80,
	"Hate Symbols":        80,
}

func minConfidence(calibration bool) float32 {
	if calibration {
		return 0
	}
	lowest := float32(math.MaxFloat32)
	for _, t := range thresholds {
		lowest = min(lowest, t)
	}
	return lowest
}

type decision struct {
	Rejected bool
	Label    string
}

func decide(labels []types.ModerationLabel) decision {
	parents := make(map[string]string, len(labels))
	for _, l := range labels {
		parents[aws.ToString(l.Name)] = aws.ToString(l.ParentName)
	}

	var d decision
	var best float32
	for _, l := range labels {
		top := topLevel(aws.ToString(l.Name), parents)
		threshold, ok := thresholds[top]
		if !ok {
			if !categories[top] {
				slog.Warn("unknown moderation category", "category", top, "label", aws.ToString(l.Name))
			}
			continue
		}
		if c := aws.ToFloat32(l.Confidence); c >= threshold && c > best {
			d = decision{Rejected: true, Label: aws.ToString(l.Name)}
			best = c
		}
	}
	return d
}

// topLevel follows ParentName up from name; an ancestor the response
// doesn't list ends the walk.
func topLevel(name string, parents map[string]string) string {
	for range 3 {
		parent, ok := parents[name]
		if !ok || parent == "" {
			return name
		}
		name = parent
	}
	return name
}
