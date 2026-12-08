package routes

import (
	"errors"
	"strings"
	"testing"

	"github.com/damongolding/immich-kiosk/internal/common"
	"github.com/damongolding/immich-kiosk/internal/immich"
	"github.com/damongolding/immich-kiosk/internal/kiosk"
)

func mosaicPhoto(id string, portrait bool) common.ViewImageData {
	return common.ViewImageData{ImageData: "preview", User: "owner",
		ImmichAsset: immich.Asset{ID: id, Type: immich.ImageType, IsPortrait: portrait}}
}

func TestMosaicPresets(t *testing.T) {
	for name, preset := range kiosk.Mosaics {
		for _, lead := range []byte{'p', 'l'} {
			if strings.IndexByte(preset, lead) < 0 {
				continue
			}
			id := 'a'
			photos := collectMosaic(mosaicPhoto("first", lead == 'p'), preset, true, func(p bool) (common.ViewImageData, error) {
				id++
				return mosaicPhoto(string(id), p), nil
			})
			if len(photos) != len(preset) {
				t.Fatalf("%s returned %d photos", name, len(photos))
			}
			for i, photo := range photos {
				if photo.ImmichAsset.IsPortrait != (preset[i] == 'p') {
					t.Fatalf("%s slot %d has wrong orientation", name, i)
				}
			}
		}
		entry := "id:owner|guest"
		got, ids := kiosk.SplitMosaicHistory("*" + name + "|" + entry)
		if got != name || ids != entry {
			t.Fatalf("history lost %q", name)
		}
	}
	if name, ids := kiosk.SplitMosaicHistory("id:owner|guest"); name != "" || ids != "id:owner|guest" {
		t.Fatal("legacy history changed")
	}
}

func TestIncompleteMosaic(t *testing.T) {
	first := mosaicPhoto("lead", true)
	other := mosaicPhoto("other", false)
	wrongUser, wrongSource, video := other, other, other
	wrongUser.User = "elsewhere"
	wrongSource.ImmichAsset.BucketID = "another album"
	video.ImmichAsset.Type = immich.VideoType
	for _, candidate := range []common.ViewImageData{first, wrongUser, wrongSource, video, mosaicPhoto("portrait", true), {}} {
		calls := 0
		photos := collectMosaic(first, "pll", true, func(bool) (common.ViewImageData, error) {
			calls++
			return candidate, nil
		})
		if photos != nil || calls != 3 {
			t.Fatalf("incomplete group returned %d photos after %d calls", len(photos), calls)
		}
	}
	if photos := collectMosaic(first, "pll", true, func(bool) (common.ViewImageData, error) {
		return common.ViewImageData{}, errors.New("no more images")
	}); photos != nil {
		t.Fatal("failed draw returned a group")
	}
}

func TestMosaicSelection(t *testing.T) {
	if !mosaicAllowed(nil, "landscape-grid") || mosaicAllowed([]string{}, "landscape-grid") ||
		mosaicAllowed([]string{"portrait-columns"}, "landscape-grid") || !mosaicAllowed([]string{"landscape-grid"}, "landscape-grid") {
		t.Fatal("allowlist must distinguish omitted, empty and selected layouts")
	}
	const ids = "a:user,b:user,c:user"
	if offlineHistoryFilename("*portrait-columns|"+ids) != mosaicCacheFilename("portrait-columns", "auserbusercuser") ||
		offlineHistoryFilename("*"+ids) != generateCacheFilename("auserbusercuser") {
		t.Fatal("offline history must locate both grouped and legacy files")
	}
}
