package repomcp

import (
	"context"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// Build maps repository.Build to and from its MCP tool shape.
type Build struct {
	KeyboardRepo  repository.KeyboardRepository
	SwitchRepo    repository.SwitchRepository
	ECPartRepo    repository.ECPartRepository
	KeycapSetRepo repository.KeycapSetRepository
	ArtisanRepo   repository.ArtisanRepository
}

// ToMCP never signs an image URL, unlike
// [github.com/roguekeyboards/mykeebs-api/internal/repoapi.Build.ToAPI] - it reports
// only HasImages, so this can't fail on a signing error. It leaves TotalCost
// unset, since that needs the referenced parts. The owner always sees their
// own Stabs.Price; a non-owner sees it only if ownerPrefs.ShowPriceToOthers.
func (b Build) ToMCP(build repository.Build, isOwner bool, ownerPrefs repository.ProfilePreferences) schema.Build {
	return schema.Build{
		ID:            build.ID,
		Keyboard:      build.Keyboard,
		BuildType:     build.EffectiveBuildType(),
		Plate:         build.Plate,
		PCB:           build.PCB,
		CaseMountType: b.caseMountTypeToMCP(build.CaseMountType),
		Stabs:         b.stabsToMCP(build.Stabs, isOwner, ownerPrefs),
		Foam:          build.Foam,
		Switches:      b.switchEntriesToMCP(build.Switches),
		ECParts:       b.ecPartEntriesToMCP(build.ECParts),
		KeycapKits:    b.keycapKitEntriesToMCP(build.KeycapKits),
		Artisans:      build.Artisans,
		BuildDate:     build.BuildDate,
		Notes:         build.Notes,
		Visibility:    ownerVisibility(build.Visibility, isOwner),
		HasImages:     anyVisible(build.Images, func(e repository.BuildImageEntry) repository.ImageStatus { return e.Status }, isOwner),
	}
}

// ImagesToMCP lists the build's images the caller may see, in the order
// they were added. Only the owner sees each one's status.
func (b Build) ImagesToMCP(build repository.Build, isOwner bool) []schema.BuildImage {
	out := []schema.BuildImage{}
	for _, img := range repository.SortedBuildImages(build.Images) {
		if !img.Status.VisibleTo(isOwner) {
			continue
		}
		entry := schema.BuildImage{ImageID: img.ImageID}
		entry.Status, entry.RejectionReason = imageStatusToMCP(true, img.Status, img.RejectionReason, isOwner)
		out = append(out, entry)
	}

	return out
}

// ToMCPResolved is [Build.ToMCP] with the referenced parts looked up: a
// plate or PCB its keyboard no longer has is left out, as
// [github.com/roguekeyboards/mykeebs-api/internal/repoapi.Build.ToAPI] does, so the
// result can be sent back to update_build as is, and TotalCost is set under
// the same rule as Stabs.Price.
func (b Build) ToMCPResolved(
	ctx context.Context, build repository.Build, isOwner bool, ownerPrefs repository.ProfilePreferences,
) (schema.Build, error) {
	kb, err := b.KeyboardRepo.Get(ctx, build.UserID, build.Keyboard)
	if err != nil {
		return schema.Build{}, fmt.Errorf("getting keyboard %q for build %q: %w", build.Keyboard, build.ID, err)
	}
	if kb.Plate(build.Plate) == nil {
		build.Plate = nil
	}
	if kb.PCB(build.PCB) == nil {
		build.PCB = nil
	}

	out := b.ToMCP(build, isOwner, ownerPrefs)
	if ownerPrefs.ShowPriceSingle(isOwner) {
		out.TotalCost, err = b.totalCost(ctx, build, kb)
		if err != nil {
			return schema.Build{}, err
		}
	}
	out.Currency = ownerPrefs.CurrencyFor(out.TotalCost)

	return out, nil
}

// FromMCP leaves ID and UserID unset: the caller sets ID, and UserID comes
// from ctx in the repository layer. Images are left unset too - never
// carried in a build write, managed one at a time via their own tools.
func (b Build) FromMCP(in schema.BuildInput) repository.Build {
	return repository.Build{
		Keyboard:      in.Keyboard,
		BuildType:     in.BuildType,
		Plate:         in.Plate,
		PCB:           in.PCB,
		CaseMountType: b.caseMountTypeFromMCP(in.CaseMountType),
		Stabs:         b.stabsFromMCP(in.Stabs),
		Foam:          in.Foam,
		Switches:      b.switchEntriesFromMCP(in.Switches),
		ECParts:       b.ecPartEntriesFromMCP(in.ECParts),
		KeycapKits:    b.keycapKitEntriesFromMCP(in.KeycapKits),
		Artisans:      in.Artisans,
		BuildDate:     in.BuildDate,
		Notes:         in.Notes,
		Visibility:    repository.Visibility(in.Visibility),
	}
}

// ToMCPSummary denormalizes the keyboard via KeyboardRepo.Get and reports
// HasImages rather than a signed URL. Unlike [Build.ToMCP], the owner
// isn't unconditionally shown price here. Parts are only fetched when
// TotalCost will be shown, since cost is all this uses them for.
func (b Build) ToMCPSummary(
	ctx context.Context, build repository.Build, isOwner bool, ownerPrefs repository.ProfilePreferences,
) (schema.BuildSummary, error) {
	summary := schema.BuildSummary{
		ID:         build.ID,
		KeyboardID: build.Keyboard,
		BuildType:  build.EffectiveBuildType(),
		BuildDate:  build.BuildDate,
		HasImages:  anyVisible(build.Images, func(e repository.BuildImageEntry) repository.ImageStatus { return e.Status }, isOwner),
	}
	if isOwner {
		v := string(build.Visibility)
		summary.Visibility = &v
	}

	kb, err := b.KeyboardRepo.Get(ctx, build.UserID, build.Keyboard)
	if err != nil {
		return schema.BuildSummary{}, fmt.Errorf("getting keyboard %q for build %q: %w", build.Keyboard, build.ID, err)
	}
	summary.Keyboard = &schema.BuildSummaryKeyboard{Brand: kb.Brand, Name: kb.Name}

	if ownerPrefs.ShowPriceSummary(isOwner) {
		summary.TotalCost, err = b.totalCost(ctx, build, kb)
		if err != nil {
			return schema.BuildSummary{}, err
		}
	}
	summary.Currency = ownerPrefs.CurrencyFor(summary.TotalCost)

	return summary, nil
}

// totalCost mirrors
// [github.com/roguekeyboards/mykeebs-api/internal/repoapi.Build.ToAPI]'s
// TotalCost, given the build's keyboard.
func (b Build) totalCost(ctx context.Context, build repository.Build, kb *repository.Keyboard) (*float64, error) {
	switchesCost, err := b.switchesCost(ctx, build.UserID, build.Switches)
	if err != nil {
		return nil, err
	}

	ecPartsCost, err := b.ecPartsCost(ctx, build.UserID, build.ECParts)
	if err != nil {
		return nil, err
	}

	keycapKitsCost, err := b.keycapKitsCost(ctx, build.UserID, build.KeycapKits)
	if err != nil {
		return nil, err
	}

	artisansCost, err := b.artisansCost(ctx, build.UserID, build.Artisans)
	if err != nil {
		return nil, err
	}

	var stabsPrice *float64
	if build.Stabs != nil {
		stabsPrice = build.Stabs.Price
	}

	return roundCents(sumKnownCosts(
		kb.Purchase.Price, kb.Plate(build.Plate).Price(), kb.PCB(build.PCB).Price(),
		switchesCost, ecPartsCost, keycapKitsCost, artisansCost, stabsPrice)), nil
}

// switchesCost mirrors
// [github.com/roguekeyboards/mykeebs-api/internal/repoapi.Build.switchEntriesResolvedToAPI]'s
// calculation: each entry at
// [github.com/roguekeyboards/mykeebs-api/internal/repository.BulkPurchases.UnitPrice]*Count,
// leaving out entries with no known unit price.
func (b Build) switchesCost(ctx context.Context, ownerID string, entries []repository.BuildSwitchEntry) (*float64, error) {
	costs := make([]*float64, 0, len(entries))

	for _, e := range entries {
		sw, err := b.SwitchRepo.Get(ctx, ownerID, e.Switch)
		if err != nil {
			return nil, fmt.Errorf("getting switch %q: %w", e.Switch, err)
		}

		if unitPrice := sw.Purchases.UnitPrice(); unitPrice != nil {
			entryCost := *unitPrice * float64(e.Count)
			costs = append(costs, &entryCost)
		}
	}

	return sumKnownCosts(costs...), nil
}

// ecPartsCost prices each entry the same way as switchesCost.
func (b Build) ecPartsCost(ctx context.Context, ownerID string, entries []repository.BuildECPartEntry) (*float64, error) {
	costs := make([]*float64, 0, len(entries))

	for _, e := range entries {
		p, err := b.ECPartRepo.Get(ctx, ownerID, e.ECPart)
		if err != nil {
			return nil, fmt.Errorf("getting EC part %q: %w", e.ECPart, err)
		}

		if unitPrice := p.Purchases.UnitPrice(); unitPrice != nil {
			entryCost := *unitPrice * float64(e.Count)
			costs = append(costs, &entryCost)
		}
	}

	return sumKnownCosts(costs...), nil
}

// keycapKitsCost mirrors
// [github.com/roguekeyboards/mykeebs-api/internal/repoapi.Build.keycapSetRefsToAPI]'s
// calculation: a kit listed more than once is priced once.
func (b Build) keycapKitsCost(
	ctx context.Context, ownerID string, entries []repository.BuildKeycapKitEntry,
) (*float64, error) {
	costs := make([]*float64, 0, len(entries))
	seen := map[repository.BuildKeycapKitEntry]bool{}

	for _, e := range entries {
		if seen[e] {
			continue
		}
		seen[e] = true

		ks, err := b.KeycapSetRepo.Get(ctx, ownerID, e.KeycapSet)
		if err != nil {
			return nil, fmt.Errorf("getting keycap set %q: %w", e.KeycapSet, err)
		}

		kit := findKit(&e.Kit, ks.Kits)
		if kit == nil {
			return nil, fmt.Errorf("getting kit %q of keycap set %q: %w", e.Kit, e.KeycapSet, repository.ErrNotFound)
		}
		costs = append(costs, kit.Purchase.Price)
	}

	return sumKnownCosts(costs...), nil
}

// artisansCost sums the artisans' purchase prices, leaving out those with
// none.
func (b Build) artisansCost(ctx context.Context, ownerID string, ids []string) (*float64, error) {
	costs := make([]*float64, 0, len(ids))

	for _, id := range ids {
		a, err := b.ArtisanRepo.Get(ctx, ownerID, id)
		if err != nil {
			return nil, fmt.Errorf("getting artisan %q: %w", id, err)
		}
		costs = append(costs, a.Purchase.Price)
	}

	return sumKnownCosts(costs...), nil
}

func (b Build) caseMountTypeToMCP(cmt *repository.BuildCaseMountType) *schema.BuildCaseMountType {
	if cmt == nil {
		return nil
	}

	return &schema.BuildCaseMountType{
		Type:      cmt.Type,
		Durometer: cmt.Durometer,
	}
}

func (b Build) caseMountTypeFromMCP(cmt *schema.BuildCaseMountType) *repository.BuildCaseMountType {
	if cmt == nil {
		return nil
	}

	return &repository.BuildCaseMountType{
		Type:      cmt.Type,
		Durometer: cmt.Durometer,
	}
}

func (b Build) stabsToMCP(s *repository.BuildStabs, isOwner bool, ownerPrefs repository.ProfilePreferences) *schema.BuildStabs {
	if s == nil {
		return nil
	}

	out := &schema.BuildStabs{
		Name:      s.Name,
		MountType: s.MountType,
	}
	if ownerPrefs.ShowPriceSingle(isOwner) {
		out.Price = s.Price
	}
	out.Currency = ownerPrefs.CurrencyFor(out.Price)
	if *out == (schema.BuildStabs{}) {
		return nil
	}

	return out
}

func (b Build) stabsFromMCP(s *schema.BuildStabsInput) *repository.BuildStabs {
	if s == nil {
		return nil
	}

	return &repository.BuildStabs{
		Name:      s.Name,
		MountType: s.MountType,
		Price:     s.Price,
	}
}

func (b Build) switchEntriesToMCP(entries []repository.BuildSwitchEntry) []schema.BuildSwitchEntry {
	if entries == nil {
		return nil
	}

	out := make([]schema.BuildSwitchEntry, len(entries))
	for i, e := range entries {
		out[i] = schema.BuildSwitchEntry{Switch: e.Switch, Count: e.Count}
	}

	return out
}

func (b Build) switchEntriesFromMCP(entries []schema.BuildSwitchEntry) []repository.BuildSwitchEntry {
	if entries == nil {
		return nil
	}

	out := make([]repository.BuildSwitchEntry, len(entries))
	for i, e := range entries {
		out[i] = repository.BuildSwitchEntry{Switch: e.Switch, Count: e.Count}
	}

	return out
}

func (b Build) keycapKitEntriesToMCP(entries []repository.BuildKeycapKitEntry) []schema.BuildKeycapKitEntry {
	if entries == nil {
		return nil
	}

	out := make([]schema.BuildKeycapKitEntry, len(entries))
	for i, e := range entries {
		out[i] = schema.BuildKeycapKitEntry{KeycapSet: e.KeycapSet, Kit: e.Kit}
	}

	return out
}

func (b Build) keycapKitEntriesFromMCP(entries []schema.BuildKeycapKitEntry) []repository.BuildKeycapKitEntry {
	if entries == nil {
		return nil
	}

	out := make([]repository.BuildKeycapKitEntry, len(entries))
	for i, e := range entries {
		out[i] = repository.BuildKeycapKitEntry{KeycapSet: e.KeycapSet, Kit: e.Kit}
	}

	return out
}

func (b Build) ecPartEntriesToMCP(entries []repository.BuildECPartEntry) []schema.BuildECPartEntry {
	if entries == nil {
		return nil
	}

	out := make([]schema.BuildECPartEntry, len(entries))
	for i, e := range entries {
		out[i] = schema.BuildECPartEntry{ECPart: e.ECPart, Count: e.Count}
	}

	return out
}

func (b Build) ecPartEntriesFromMCP(entries []schema.BuildECPartEntry) []repository.BuildECPartEntry {
	if entries == nil {
		return nil
	}

	out := make([]repository.BuildECPartEntry, len(entries))
	for i, e := range entries {
		out[i] = repository.BuildECPartEntry{ECPart: e.ECPart, Count: e.Count}
	}

	return out
}
