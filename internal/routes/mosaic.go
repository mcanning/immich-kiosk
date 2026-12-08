package routes

import (
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/damongolding/immich-kiosk/internal/common"
	"github.com/damongolding/immich-kiosk/internal/immich"
	"github.com/damongolding/immich-kiosk/internal/kiosk"
)

func mosaicAllowed(allowed []string, name string) bool {
	return allowed == nil || slices.Contains(allowed, name)
}

// Keep the usual single/split rotation on two out of three draws.
func generateMosaic(view common.ViewData, c common.ContextCopy, prefetch bool) (common.ViewData, error) {
	first, err := ProcessViewImageData(view.Config, c, prefetch)
	if err != nil {
		return view, err
	}
	view.Assets = []common.ViewImageData{first}
	// Show the first asset immediately on a cold start; prefetch and offline builds can finish a group.
	coldStart := len(view.History) == 0 && !prefetch && !view.UseOfflineMode
	if coldStart || first.ImmichAsset.Type != immich.ImageType {
		return view, nil
	}

	orientation := byte('l')
	if first.ImmichAsset.IsPortrait {
		orientation = 'p'
	}
	var name, slots string
	if rand.IntN(3) == 0 {
		var choices []string
		for id, layout := range kiosk.Mosaics {
			if strings.IndexByte(layout, orientation) >= 0 && mosaicAllowed(view.MosaicLayouts, id) {
				choices = append(choices, id)
			}
		}
		if len(choices) > 0 {
			name = choices[rand.IntN(len(choices))]
			slots = kiosk.Mosaics[name]
		}
	}
	if slots == "" {
		if orientation != 'p' {
			return view, nil
		}
		slots = "pp"
	}

	cfg := view.Config
	cfg.SelectedUser = first.User
	cfg.ShowVideos = false
	options := common.ViewImageDataOptions{
		RelativeAssetWanted:   cfg.SplitviewSource == kiosk.SplitviewSourceSame,
		RelativeAssetBucket:   first.ImmichAsset.Bucket,
		RelativeAssetBucketID: first.ImmichAsset.BucketID,
	}
	photos := collectMosaic(first, slots, options.RelativeAssetWanted, func(portrait bool) (common.ViewImageData, error) {
		options.ImageOrientation = immich.LandscapeOrientation
		if portrait {
			options.ImageOrientation = immich.PortraitOrientation
		}
		return ProcessViewImageDataWithOptions(cfg, c, prefetch, options)
	})
	if photos != nil {
		view.Assets, view.Mosaic = photos, name
	}
	return view, nil
}

// Fill slots in display order. An incomplete layout falls back to the original photo.
func collectMosaic(first common.ViewImageData, slots string, sameSource bool, nextPhoto func(bool) (common.ViewImageData, error)) []common.ViewImageData {
	lead := strings.IndexByte(slots, 'l')
	if first.ImmichAsset.IsPortrait {
		lead = strings.IndexByte(slots, 'p')
	}
	photos := make([]common.ViewImageData, len(slots))
	photos[lead] = first
	seen := map[string]bool{first.ImmichAsset.ID: true}
	spares := 2
	for i := range slots {
		if i == lead {
			continue
		}
		portrait := slots[i] == 'p'
		for {
			next, err := nextPhoto(portrait)
			if err != nil {
				return nil
			}
			a := next.ImmichAsset
			if a.ID != "" && !seen[a.ID] && a.Type == immich.ImageType && a.IsPortrait == portrait && next.User == first.User && next.ImageData != "" &&
				(!sameSource || (a.Bucket == first.ImmichAsset.Bucket && a.BucketID == first.ImmichAsset.BucketID)) {
				photos[i] = next
				seen[a.ID] = true
				break
			}
			if spares == 0 {
				return nil
			}
			spares--
		}
	}
	return photos
}
