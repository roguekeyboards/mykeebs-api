package repoapi

import (
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

func bulkPurchasesToAPI(ps repository.BulkPurchases, isOwner bool, ownerPrefs repository.ProfilePreferences) (*[]api.BulkPurchase, error) {
	if len(ps) == 0 {
		return nil, nil //nolint:nilnil // no purchases is a valid, expected result
	}

	out := make([]api.BulkPurchase, len(ps))
	for i, p := range ps {
		var err error
		if out[i], err = bulkPurchaseToAPI(p, isOwner, ownerPrefs); err != nil {
			return nil, fmt.Errorf("purchases[%d]: %w", i, err)
		}
	}

	return &out, nil
}

func bulkPurchaseToAPI(p repository.BulkPurchase, isOwner bool, ownerPrefs repository.ProfilePreferences) (api.BulkPurchase, error) {
	out := api.BulkPurchase{
		Vendor:      p.Vendor,
		OrderStatus: p.OrderStatus,
		Quantity:    p.Quantity,
	}
	if ownerPrefs.ShowPriceSingle(isOwner) {
		out.Price = p.Price
	}
	out.Currency = ownerPrefs.CurrencyFor(out.Price)
	if p.OrderDate != nil {
		d, err := parseAPIDate(*p.OrderDate)
		if err != nil {
			return api.BulkPurchase{}, fmt.Errorf("parsing order_date: %w", err)
		}
		out.OrderDate = d
	}
	if p.DeliveryDate != nil {
		d, err := parseAPIDate(*p.DeliveryDate)
		if err != nil {
			return api.BulkPurchase{}, fmt.Errorf("parsing delivery_date: %w", err)
		}
		out.DeliveryDate = d
	}
	if p.EstimatedDeliveryDate != nil {
		d, err := parseAPIDate(*p.EstimatedDeliveryDate)
		if err != nil {
			return api.BulkPurchase{}, fmt.Errorf("parsing estimated_delivery_date: %w", err)
		}
		out.EstimatedDeliveryDate = d
	}

	return out, nil
}

func bulkPurchasesToRepo(purchases *[]api.BulkPurchaseInput) repository.BulkPurchases {
	if purchases == nil || len(*purchases) == 0 {
		return nil
	}
	out := make(repository.BulkPurchases, len(*purchases))
	for i, p := range *purchases {
		out[i] = bulkPurchaseToRepo(p)
	}
	return out.WithoutEmpty()
}

func bulkPurchaseToRepo(p api.BulkPurchaseInput) repository.BulkPurchase {
	out := repository.BulkPurchase{
		Vendor:      p.Vendor,
		Price:       p.Price,
		OrderStatus: p.OrderStatus,
		Quantity:    p.Quantity,
	}
	if p.OrderDate != nil {
		str := p.OrderDate.Format(dateLayout)
		out.OrderDate = &str
	}
	if p.DeliveryDate != nil {
		str := p.DeliveryDate.Format(dateLayout)
		out.DeliveryDate = &str
	}
	if p.EstimatedDeliveryDate != nil {
		str := p.EstimatedDeliveryDate.Format(dateLayout)
		out.EstimatedDeliveryDate = &str
	}

	return out
}

// stripBulkPurchasePrices clears price and currency from every purchase,
// dropping any left empty.
func stripBulkPurchasePrices(purchases *[]api.BulkPurchase) *[]api.BulkPurchase {
	if purchases == nil {
		return nil
	}

	kept := make([]api.BulkPurchase, 0, len(*purchases))
	for _, p := range *purchases {
		p.Price = nil
		p.Currency = nil
		if p != (api.BulkPurchase{}) {
			kept = append(kept, p)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return &kept
}
