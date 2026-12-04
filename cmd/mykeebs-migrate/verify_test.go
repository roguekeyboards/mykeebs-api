package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
)

type VerifySuite struct {
	suite.Suite
}

func TestVerifySuite(t *testing.T) {
	suite.Run(t, new(VerifySuite))
}

func (s *VerifySuite) TestCompareScalars_CurrencyDiffers_Matches() {
	dump := `{"id":"a","brand":"B","purchase":{"price":10,"currency":"EUR"},"stabs":{"price":5,"currency":"EUR"},"currency":"EUR"}`
	live := `{"id":"b","brand":"B","purchase":{"price":10,"currency":"USD"},"stabs":{"price":5,"currency":"USD"},"currency":"USD"}`

	ok, detail := compareScalars([]byte(dump), []byte(live))

	s.True(ok, detail)
}

func (s *VerifySuite) TestCompareScalars_DumpPredatesCurrency_Matches() {
	dump := `{"brand":"B","kits":[{"name":"Base","purchase":{"price":10}}]}`
	live := `{"brand":"B","kits":[{"name":"Base","purchase":{"price":10,"currency":"USD"}}]}`

	ok, detail := compareScalars([]byte(dump), []byte(live))

	s.True(ok, detail)
}

func (s *VerifySuite) TestCompareScalars_PriceDiffers_Mismatch() {
	dump := `{"brand":"B","purchase":{"price":10,"currency":"USD"}}`
	live := `{"brand":"B","purchase":{"price":12,"currency":"USD"}}`

	ok, _ := compareScalars([]byte(dump), []byte(live))

	s.False(ok)
}

func (s *VerifySuite) TestCompareKeyboards_LegacyDumpMatchesUpgradedLive() {
	dump := `{"id":"a","brand":"B","purchase":{"price":10},` +
		`"design":{"top_case":{"material":"Aluminum"},"plates":["AL","AL","PC"]},"pcb":{"firmware":"QMK/VIA"}}`
	live := `{"id":"b","brand":"B","purchase":{"price":10,"currency":"USD"},"total_cost":10,"currency":"USD",` +
		`"design":{"top_case":{"material":"Aluminum"}},` +
		`"plates":[{"id":"n1","material":"AL"},{"id":"n2","material":"AL"},{"id":"n3","material":"PC"}],` +
		`"pcbs":[{"id":"n4","firmware":"QMK/VIA"}]}`

	ok, detail := compareKeyboards([]byte(dump), []byte(live))

	s.True(ok, detail)
}

func (s *VerifySuite) TestCompareKeyboards_PartDiffers_Mismatch() {
	dump := `{"brand":"B","plates":[{"id":"p1","material":"AL","color":"Black"}]}`
	live := `{"brand":"B","plates":[{"id":"n1","material":"AL","color":"Silver"}]}`

	ok, _ := compareKeyboards([]byte(dump), []byte(live))

	s.False(ok)
}

func (s *VerifySuite) TestComparePartRef() {
	ids := map[string]string{"p-old": "p-new"}

	s.Empty(comparePartRef("plate", nil, nil, ids))
	s.Empty(comparePartRef("plate", new("p-old"), new("p-new"), ids))
	s.NotEmpty(comparePartRef("plate", new("p-old"), new("other"), ids))
	s.NotEmpty(comparePartRef("plate", new("p-old"), nil, ids))
	s.NotEmpty(comparePartRef("plate", nil, new("p-new"), ids))
}

func (s *VerifySuite) TestCompareKeycapSetRef() {
	m := &idMap{KeycapSets: map[string]*mappedKeycaps{"set-old": {NewID: "set-new"}}}

	s.Empty(compareKeycapSetRef([]byte(`{"keycap_set":{"id":"set-old"}}`), []byte(`{"keycap_set":{"id":"set-new"}}`), m))
	s.Empty(compareKeycapSetRef([]byte(`{}`), []byte(`{}`), m))
	s.NotEmpty(compareKeycapSetRef([]byte(`{"keycap_set":{"id":"set-old"}}`), []byte(`{}`), m))
	s.NotEmpty(compareKeycapSetRef([]byte(`{"keycap_set":{"id":"set-other"}}`), []byte(`{"keycap_set":{"id":"set-new"}}`), m))
}

func (s *VerifySuite) ecBuildMap() *idMap {
	return &idMap{
		Keyboards: map[string]*mappedEntity{"kb-old": {NewID: "kb-new"}},
		ECParts:   map[string]*mappedEntity{"ec-old": {NewID: "ec-new"}},
		Artisans:  map[string]*mappedEntity{"art-old": {NewID: "art-new"}},
	}
}

func (s *VerifySuite) TestCompareBuildRefs_ECPartsRemapped_Matches() {
	dump := api.Build{
		BuildType: "EC",
		Keyboard:  api.BuildKeyboardRef{Id: "kb-old"},
		EcParts:   &[]api.BuildECPartEntryResolved{{Count: 87, EcPart: api.BuildECPartRef{Id: "ec-old"}}},
	}
	live := api.Build{
		BuildType: "EC",
		Keyboard:  api.BuildKeyboardRef{Id: "kb-new"},
		EcParts:   &[]api.BuildECPartEntryResolved{{Count: 87, EcPart: api.BuildECPartRef{Id: "ec-new"}}},
	}

	s.Empty(compareBuildRefs(dump, live, s.ecBuildMap()))
}

func (s *VerifySuite) TestCompareBuildRefs_ECPartCountDiffers_Mismatch() {
	dump := api.Build{
		BuildType: "EC",
		Keyboard:  api.BuildKeyboardRef{Id: "kb-old"},
		EcParts:   &[]api.BuildECPartEntryResolved{{Count: 87, EcPart: api.BuildECPartRef{Id: "ec-old"}}},
	}
	live := api.Build{
		BuildType: "EC",
		Keyboard:  api.BuildKeyboardRef{Id: "kb-new"},
		EcParts:   &[]api.BuildECPartEntryResolved{{Count: 60, EcPart: api.BuildECPartRef{Id: "ec-new"}}},
	}

	s.Contains(compareBuildRefs(dump, live, s.ecBuildMap()), "ec_part[0] count")
}

func (s *VerifySuite) TestCompareBuildRefs_DumpPredatesBuildType_MatchesMX() {
	dump := api.Build{Keyboard: api.BuildKeyboardRef{Id: "kb-old"}}
	live := api.Build{BuildType: "MX", Keyboard: api.BuildKeyboardRef{Id: "kb-new"}}

	s.Empty(compareBuildRefs(dump, live, s.ecBuildMap()))
}

func (s *VerifySuite) TestCompareBuildRefs_BuildTypeDiffers_Mismatch() {
	dump := api.Build{BuildType: "EC", Keyboard: api.BuildKeyboardRef{Id: "kb-old"}}
	live := api.Build{BuildType: "MX", Keyboard: api.BuildKeyboardRef{Id: "kb-new"}}

	s.Contains(compareBuildRefs(dump, live, s.ecBuildMap()), "build_type")
}

func (s *VerifySuite) TestCompareBuildRefs_ArtisansRemapped_Matches() {
	dump := api.Build{Keyboard: api.BuildKeyboardRef{Id: "kb-old"}, Artisans: &[]api.BuildArtisanRef{{Id: "art-old"}}}
	live := api.Build{BuildType: "MX", Keyboard: api.BuildKeyboardRef{Id: "kb-new"}, Artisans: &[]api.BuildArtisanRef{{Id: "art-new"}}}

	s.Empty(compareBuildRefs(dump, live, s.ecBuildMap()))
}

func (s *VerifySuite) TestCompareBuildRefs_ArtisanMissingLive_Mismatch() {
	dump := api.Build{Keyboard: api.BuildKeyboardRef{Id: "kb-old"}, Artisans: &[]api.BuildArtisanRef{{Id: "art-old"}}}
	live := api.Build{BuildType: "MX", Keyboard: api.BuildKeyboardRef{Id: "kb-new"}}

	s.Contains(compareBuildRefs(dump, live, s.ecBuildMap()), "artisan count")
}

func (s *VerifySuite) keycapMap() *mappedKeycaps {
	return &mappedKeycaps{NewID: "set-new", Kits: map[string]string{"k1": "n1", "k2": "n2"}}
}

func (s *VerifySuite) TestCompareKeycapSets_KitsRemapped_Matches() {
	dump := `{"id":"set-old","name":"X","primary_kit_id":"k2","order_status":"Delivered",` +
		`"kits":[{"kit_id":"k1","name":"Base","image":{"url":"a"}},{"kit_id":"k2","name":"Novelties","purchase":{"price":10}}]}`
	live := `{"id":"set-new","name":"X","primary_kit_id":"n2","total_cost":10,"currency":"USD",` +
		`"kits":[{"kit_id":"n1","name":"Base","image":{"url":"b"}},{"kit_id":"n2","name":"Novelties","purchase":{"price":10,"currency":"USD"}}]}`

	ok, detail := compareKeycapSets([]byte(dump), []byte(live), s.keycapMap())

	s.True(ok, detail)
}

func (s *VerifySuite) TestCompareKeycapSets_KitPurchaseDiffers_Mismatch() {
	dump := `{"name":"X","kits":[{"kit_id":"k1","name":"Base","purchase":{"price":10}}]}`
	live := `{"name":"X","kits":[{"kit_id":"n1","name":"Base"}]}`

	ok, _ := compareKeycapSets([]byte(dump), []byte(live), s.keycapMap())

	s.False(ok)
}

func (s *VerifySuite) TestCompareKeycapSets_PrimaryKitDiffers_Mismatch() {
	dump := `{"name":"X","primary_kit_id":"k1","kits":[{"kit_id":"k1","name":"Base"},{"kit_id":"k2","name":"Novelties"}]}`
	live := `{"name":"X","primary_kit_id":"n2","kits":[{"kit_id":"n1","name":"Base"},{"kit_id":"n2","name":"Novelties"}]}`

	ok, _ := compareKeycapSets([]byte(dump), []byte(live), s.keycapMap())

	s.False(ok)
}

func (s *VerifySuite) TestCompareKeycapSets_UnmappedKit_Mismatch() {
	dump := `{"name":"X","kits":[{"kit_id":"k9","name":"Base"}]}`
	live := `{"name":"X","kits":[{"kit_id":"n9","name":"Base"}]}`

	ok, detail := compareKeycapSets([]byte(dump), []byte(live), s.keycapMap())

	s.False(ok)
	s.Contains(detail, "k9")
}

func (s *VerifySuite) TestVerifyKitImages_LiveKitImageMissingFromDump_Mismatch() {
	live := `{"kits":[{"kit_id":"n1","name":"Base","image":{"url":"http://127.0.0.1/unused"}}]}`

	st, detail := verifyKitImages(context.Background(), s.T().TempDir(), []byte(live), s.keycapMap())

	s.Equal(statusImageCountMismatch, st, detail)
}
