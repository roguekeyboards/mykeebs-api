// Package switchsplit splits part of a switch's Delivered purchases off
// into a new, modded switch, behind the REST split endpoint and MCP
// split_switch. The new switch is a copy of the original with the given
// mods and its prorated share of each purchase it draws on; the original
// keeps the rest, so the two still add up to what was bought.
package switchsplit

import (
	"context"
	"fmt"
	"math"

	"github.com/google/uuid"

	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// Entry takes Count switches from the purchase at index Purchase.
type Entry struct {
	Purchase int
	Count    int
}

// Request is a split: what to take from which purchases, and the new
// switch's full mods.
type Request struct {
	Entries []Entry
	Mods    repository.SwitchMods
}

// FieldError reports that Field breaks a split rule. Shaped like
// [github.com/roguekeyboards/mykeebs-api/internal/lookup.FieldError] so
// callers render both the same way.
type FieldError struct {
	Field  string
	Reason string
}

// Split splits req off ownerID's switch id and returns the new switch. A
// request breaking a rule returns its field errors and writes nothing. An
// approved image is copied to the new switch; a pending or rejected one
// isn't. Returns repository.ErrNotFound if the switch doesn't exist, and
// repository.ErrMutationConflict if it changed while being split.
func Split(
	ctx context.Context,
	repo repository.SwitchRepository,
	images repository.SwitchImageStore,
	ownerID, id string,
	req Request,
) (*repository.Switch, []FieldError, error) {
	sw, err := repo.Get(ctx, ownerID, id)
	if err != nil {
		return nil, nil, fmt.Errorf("getting switch %q to split: %w", id, err)
	}

	if fieldErrs := validate(ctx, sw.Purchases, req); len(fieldErrs) > 0 {
		return nil, fieldErrs, nil
	}

	copied, changes := divide(*sw, req)
	copied.ID = uuid.NewString()

	if sw.ImagePath != nil && sw.ImageStatus.Effective() == repository.ImageStatusApproved {
		key, err := repository.NewSwitchImageKey(ctx, copied.ID, uuid.NewString())
		if err != nil {
			return nil, nil, fmt.Errorf("building image key for switch %q split from %q: %w", copied.ID, id, err)
		}
		if err := images.Copy(ctx, *sw.ImagePath, key); err != nil {
			return nil, nil, fmt.Errorf("copying image of switch %q: %w", id, err)
		}
		copied.ImagePath = &key
		copied.ImageStatus = sw.ImageStatus
	}

	if err := repo.Split(ctx, id, copied, changes); err != nil {
		if copied.ImagePath != nil {
			if delErr := images.Delete(ctx, *copied.ImagePath); delErr != nil {
				log.FromContext(ctx).Error("deleting the image copied for a failed split", log.Error, delErr, log.SwitchID, id)
			}
		}
		return nil, nil, fmt.Errorf("splitting switch %q: %w", id, err)
	}

	return &copied, nil, nil
}

func validate(ctx context.Context, purchases repository.BulkPurchases, req Request) []FieldError {
	var errs []FieldError
	if req.Mods == (repository.SwitchMods{}) {
		errs = append(errs, FieldError{Field: "mods", Reason: "must set at least one mod"})
	}
	for _, fe := range lookup.ValidateSwitchMods(ctx, req.Mods) {
		errs = append(errs, FieldError{Field: fe.Field, Reason: fe.Reason})
	}
	if len(req.Entries) == 0 {
		errs = append(errs, FieldError{Field: "purchases", Reason: "must take from at least one purchase"})
	}

	seen := map[int]bool{}
	for i, e := range req.Entries {
		field := fmt.Sprintf("purchases[%d]", i)
		switch {
		case e.Purchase < 0 || e.Purchase >= len(purchases):
			errs = append(errs, FieldError{Field: field + ".purchase", Reason: fmt.Sprintf("the switch has no purchase %d", e.Purchase)})
			continue
		case seen[e.Purchase]:
			errs = append(errs, FieldError{Field: field + ".purchase", Reason: fmt.Sprintf("purchase %d is listed more than once", e.Purchase)})
			continue
		}
		seen[e.Purchase] = true

		p := purchases[e.Purchase]
		switch {
		case p.OrderStatus == nil || *p.OrderStatus != "Delivered":
			errs = append(errs, FieldError{Field: field + ".purchase", Reason: fmt.Sprintf("purchase %d isn't Delivered", e.Purchase)})
		case p.Quantity == nil:
			errs = append(errs, FieldError{Field: field + ".purchase", Reason: fmt.Sprintf("purchase %d has no quantity", e.Purchase)})
		case e.Count < 1 || e.Count > *p.Quantity:
			errs = append(errs, FieldError{Field: field + ".count", Reason: fmt.Sprintf("must be between 1 and purchase %d's quantity, %d", e.Purchase, *p.Quantity)})
		}
	}
	return errs
}

// divide returns the new switch holding req's counts from sw's purchases,
// and what taking them does to sw's purchases. req must already be valid.
func divide(sw repository.Switch, req Request) (copied repository.Switch, changes repository.SplitChanges) {
	taken := map[int]int{}
	for _, e := range req.Entries {
		taken[e.Purchase] = e.Count
	}
	changes.Count = len(sw.Purchases)

	copied = sw
	copied.ID = ""
	copied.Mods = req.Mods
	copied.Purchases = nil
	copied.ImagePath = nil
	copied.ImageStatus = ""
	copied.ImageRejectionReason = nil

	for i, p := range sw.Purchases {
		count, ok := taken[i]
		if !ok {
			continue
		}

		quantity := *p.Quantity
		share, rest := p, p
		share.Quantity = &count
		if p.Price != nil {
			sharePrice := cents(*p.Price * float64(count) / float64(quantity))
			restPrice := cents(*p.Price - sharePrice)
			share.Price, rest.Price = &sharePrice, &restPrice
		}
		copied.Purchases = append(copied.Purchases, share)

		change := repository.PurchaseSplit{Index: i, Quantity: quantity}
		if count < quantity {
			left := quantity - count
			rest.Quantity = &left
			change.Rest = &rest
		}
		changes.Purchases = append(changes.Purchases, change)
	}
	return copied, changes
}

func cents(v float64) float64 {
	return math.Round(v*100) / 100
}
