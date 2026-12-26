package addons

import (
	"errors"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func groups() []Group {
	return []Group{
		{ID: 1, Name: "Warranty", SelectionMode: "single", Options: []Option{
			{ID: 10, Label: "1 year", PriceDelta: 4900},
			{ID: 11, Label: "2 years", PriceDelta: 9900},
		}},
		{ID: 2, Name: "Bundle", SelectionMode: "multiple", MaxSelections: ptr(1), Options: []Option{
			{ID: 20, Label: "Case", PriceDelta: 1500, LinkedProductID: ptr(uint64(7))},
			{ID: 21, Label: "Charger", PriceDelta: 2500},
			{ID: 22, Label: "Sold out", ManageAvailability: true},
		}},
	}
}

func TestBuildPricesFromTheDatabase(t *testing.T) {
	configuration, err := build(groups(), []uint64{11, 20, 11}, map[uint64]bool{7: true})
	if err != nil || len(configuration) != 2 || configuration.PriceDelta() != 11400 {
		t.Fatalf("build() = %+v, %v", configuration, err)
	}
}

func TestBuildRejectsBadSelections(t *testing.T) {
	required := groups()
	required[0].IsRequired = true

	tests := map[string]struct {
		groups []Group
		ids    []uint64
		want   string
	}{
		"unknown option":   {groups(), []uint64{99}, "Add-on option 99 does not exist or is not available for this product."},
		"unavailable":      {groups(), []uint64{22}, "Add-on option 22 is currently unavailable."},
		"two in single":    {groups(), []uint64{10, 11}, `Only one option may be selected for "Warranty".`},
		"above maximum":    {groups(), []uint64{20, 21}, `At most 1 option(s) may be selected for "Bundle".`},
		"required missing": {required, nil, `Please select an option for "Warranty".`},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := build(test.groups, test.ids, map[uint64]bool{7: true})
			var invalid *ValidationError
			if !errors.As(err, &invalid) || invalid.Message != test.want {
				t.Fatalf("build() error = %v; want %q", err, test.want)
			}
		})
	}
}

func TestInactiveLinkedProductIsRefused(t *testing.T) {
	configuration, err := build(groups(), []uint64{20}, nil)
	var invalid *ValidationError
	if !errors.As(err, &invalid) || invalid.Message != "Add-on option 20 is currently unavailable." {
		t.Fatalf("build() = %+v, %v", configuration, err)
	}
}

func TestRepriceUsesCurrentPrices(t *testing.T) {
	stored := []Configuration{{{OptionID: 11, PriceDelta: 9900}, {OptionID: 99, PriceDelta: 700}}, nil}

	current := reprice(stored, []Option{{ID: 11, PriceDelta: 50000}})
	if got := current[0].PriceDelta(); got != 50700 {
		t.Fatalf("re-priced delta = %d; want the new price plus the deleted option's old one", got)
	}
	if len(current) != 2 || len(current[1]) != 0 || stored[0][0].PriceDelta != 9900 {
		t.Fatalf("reprice() = %+v, stored = %+v", current, stored)
	}
}

func TestFingerprintMatchesPHP(t *testing.T) {
	if got := (Configuration{}).Fingerprint(); got != "" {
		t.Fatalf("empty fingerprint = %q", got)
	}

	// php -r 'echo hash("sha256", "2,11");'
	want := "5ebf82661d7f4bdfd5bbd2f933f6418e88028832baa369ae30684e2d03ff0560"
	forward := Configuration{{OptionID: 2}, {OptionID: 11}}.Fingerprint()
	reversed := Configuration{{OptionID: 11}, {OptionID: 2}}.Fingerprint()
	if forward != want || reversed != want {
		t.Fatalf("fingerprints = %s, %s; want %s", forward, reversed, want)
	}
}
