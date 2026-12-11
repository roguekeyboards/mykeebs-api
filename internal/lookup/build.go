package lookup

import (
	"context"
	"fmt"
	"slices"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ValidateBuild treats an empty BuildType as MX, and rejects a durometer unless
// the case mount type is set and supports one. It doesn't check that b's
// references exist.
func ValidateBuild(ctx context.Context, b repository.Build) []FieldError {
	var checks []fieldCheck
	add := func(field string, value *string, category Category) {
		if value == nil {
			return
		}
		checks = append(checks, fieldCheck{Field: field, Value: *value, Category: category})
	}

	buildType := b.EffectiveBuildType()
	add("build_type", &buildType, CategoryBuildType)
	if b.Stabs != nil {
		add("stabs.name", b.Stabs.Name, CategoryBuildStabilizer)
		add("stabs.mount_type", b.Stabs.MountType, CategoryBuildStabilizerMountType)
	}

	fieldErrs := validateFields(ctx, checks)

	if b.CaseMountType != nil {
		fieldErrs = append(fieldErrs, validateBuildCaseMountType(ctx, *b.CaseMountType)...)
	}

	return fieldErrs
}

func validateBuildCaseMountType(ctx context.Context, cmt repository.BuildCaseMountType) []FieldError {
	var errs []FieldError

	var mountType *CaseMountTypeValue
	if cmt.Type != nil {
		category := CategoryBuildCaseMountType
		l, ok := GetCategory(ctx, category)
		var values []CaseMountTypeValue
		if ok {
			values = l.CaseMountTypeValues()
		}
		idx := slices.IndexFunc(values, func(v CaseMountTypeValue) bool { return v.Name == *cmt.Type })
		if idx == -1 {
			errs = append(errs, notApproved("case_mount_type.type", *cmt.Type, category))
		} else {
			mountType = &values[idx]
		}
	}

	if cmt.Durometer != nil {
		durometerErrs := validateFields(ctx, []fieldCheck{
			{Field: "case_mount_type.durometer", Value: *cmt.Durometer, Category: CategoryBuildDurometer},
		})
		if len(durometerErrs) == 0 && (cmt.Type == nil || mountType != nil && !mountType.SupportsDurometer) {
			durometerErrs = append(durometerErrs, FieldError{
				Field:  "case_mount_type.durometer",
				Value:  *cmt.Durometer,
				Reason: fmt.Sprintf("%q needs a case_mount_type.type that supports durometer", *cmt.Durometer),
			})
		}
		errs = append(errs, durometerErrs...)
	}

	return errs
}
