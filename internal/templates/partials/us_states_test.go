package partials

import (
	"testing"

	"github.com/damongolding/immich-kiosk/internal/config"
	"github.com/damongolding/immich-kiosk/internal/immich"
)

func TestAssetLocationAbbreviateUSStates(t *testing.T) {
	tests := []struct {
		name, state, country string
		settings             config.ImageLocation
		hideCountries        []string
		want                 string
	}{
		{
			name: "default keeps full state", state: "New Hampshire", country: "United States",
			hideCountries: []string{"united states"}, want: "Manchester, New Hampshire",
		},
		{
			name: "abbreviates with country filtered", state: "New Hampshire", country: "United States",
			settings: config.ImageLocation{AbbreviateUSStates: true}, hideCountries: []string{"united states"},
			want: "Manchester, NH",
		},
		{
			name: "abbreviates with country shown", state: " massachusetts ", country: "USA",
			settings: config.ImageLocation{AbbreviateUSStates: true},
			want:     `Manchester, MA, <br class="responsive-break"/>USA`,
		},
		{
			name: "respects hidden state", state: "New Hampshire", country: "United States",
			settings: config.ImageLocation{AbbreviateUSStates: true, HideState: true, HideCountry: true},
			want:     "Manchester",
		},
		{
			name: "keeps a similarly named foreign region", state: "New Hampshire", country: "United Kingdom",
			settings: config.ImageLocation{AbbreviateUSStates: true, HideCountry: true},
			want:     "Manchester, New Hampshire",
		},
		{
			name: "keeps state when country is missing", state: "New Hampshire",
			settings: config.ImageLocation{AbbreviateUSStates: true}, want: "Manchester, New Hampshire",
		},
		{
			name: "keeps existing abbreviation", state: "NH", country: "United States",
			settings: config.ImageLocation{AbbreviateUSStates: true, HideCountry: true}, want: "Manchester, NH",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := immich.ExifInfo{City: "Manchester", State: tt.state, Country: tt.country}
			if got := AssetLocation(info, tt.settings, tt.hideCountries); got != tt.want {
				t.Errorf("AssetLocation() = %q, want %q", got, tt.want)
			}
		})
	}
}
