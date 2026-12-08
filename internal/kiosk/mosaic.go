package kiosk

import "strings"

const (
	threeLandscapes             = "lll"
	portraitThenThreeLandscapes = "plll"
)

// Mosaic slots are ordered to match the named grid areas in frame.css.
var Mosaics = map[string]string{
	"portrait-columns":        "ppp",
	"landscape-portrait-pair": "lpp",
	"portrait-landscape-pair": "pll",
	"landscape-pair":          threeLandscapes,
	"four-portrait-columns":   "pppp",
	"portrait-pair-center":    "lppp",
	"portrait-sides":          "pllp",
	"landscape-pair-center":   "lllp",
	"landscape-grid":          "llll",
	"landscape-over-pair":     threeLandscapes,
	"landscape-center":        "plp",
	"three-landscape-bands":   threeLandscapes,
	"four-landscape-bands":    "llll",
	"landscape-over-three":    "lppp",
	"portrait-beside-three":   portraitThenThreeLandscapes,
	"offset-pairs":            portraitThenThreeLandscapes,
	"stepped-split":           portraitThenThreeLandscapes,
}

// Old history entries have no layout prefix. User names may contain a pipe.
func SplitMosaicHistory(entry string) (string, string) {
	name, assets, ok := strings.Cut(strings.TrimPrefix(entry, HistoryIndicator), "|")
	if _, known := Mosaics[name]; ok && known {
		return name, assets
	}
	return "", entry
}
