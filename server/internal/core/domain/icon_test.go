package domain_test

import (
	"strings"
	"testing"

	"server/internal/core/domain"
)

func TestIconValidateAndNormalize(t *testing.T) {
	t.Run("Should accept valid logos and hugeicons icons", func(t *testing.T) {
		color := "#34d59a"
		blend := domain.IconBlendColor
		mask := domain.IconBlendMask
		cases := []domain.Icon{
			{Collection: domain.IconCollectionLogos, Name: "chrome"},
			{Collection: domain.IconCollectionLogos, Name: "visual-studio-code", Color: &color},
			{Collection: domain.IconCollectionLogos, Name: "chrome", Color: &color, Blend: &blend},
			{Collection: domain.IconCollectionLogos, Name: "github-icon", Color: &color, Blend: &mask},
			{Collection: domain.IconCollectionHugeicons, Name: "home-01"},
			{Collection: domain.IconCollectionHugeicons, Name: "folder-01", Color: &color},
		}
		for _, ic := range cases {
			if err := ic.Validate(); err != nil {
				t.Errorf("Validate(%+v) unexpected error: %v", ic, err)
			}
		}
	})

	t.Run("Should reject invalid icons", func(t *testing.T) {
		badColor := "#34D59A"
		shortColor := "#fff"
		goodColor := "#34d59a"
		badBlend := domain.IconBlendMode("bogus")
		colorBlend := domain.IconBlendColor
		cases := []domain.Icon{
			{Collection: "lucide", Name: "home"},
			{Collection: domain.IconCollectionLogos, Name: ""},
			{Collection: domain.IconCollectionLogos, Name: "Chrome"},
			{Collection: domain.IconCollectionLogos, Name: "bad_icon"},
			{Collection: domain.IconCollectionLogos, Name: "../x"},
			{Collection: domain.IconCollectionLogos, Name: strings.Repeat("a", domain.MaxIconNameLen+1)},
			{Collection: domain.IconCollectionLogos, Name: "chrome", Color: &badColor},
			{Collection: domain.IconCollectionLogos, Name: "chrome", Color: &shortColor},
			{Collection: domain.IconCollectionLogos, Name: "chrome", Blend: &colorBlend},
			{Collection: domain.IconCollectionHugeicons, Name: "home-01", Color: &goodColor, Blend: &colorBlend},
			{Collection: domain.IconCollectionLogos, Name: "chrome", Color: &goodColor, Blend: &badBlend},
		}
		for _, ic := range cases {
			if err := ic.Validate(); err == nil {
				t.Errorf("Validate(%+v) expected error, got nil", ic)
			}
		}
	})

	t.Run("Should normalize uppercase color, empty color, and default blend", func(t *testing.T) {
		upper := " #34D59A "
		hardLight := domain.IconBlendHardLight
		ic := domain.Icon{
			Collection: domain.IconCollectionLogos,
			Name:       " chrome ",
			Color:      &upper,
			Blend:      &hardLight,
		}
		ic.Normalize()
		if ic.Name != "chrome" || ic.Color == nil || *ic.Color != "#34d59a" || ic.Blend != nil {
			t.Fatalf("unexpected normalized icon: %+v", ic)
		}

		empty := "  "
		ic2 := domain.Icon{
			Collection: domain.IconCollectionLogos,
			Name:       "chrome",
			Color:      &empty,
			Blend:      &hardLight,
		}
		ic2.Normalize()
		if ic2.Color != nil || ic2.Blend != nil {
			t.Fatalf("expected nil color and blend, got %+v", ic2)
		}
	})
}
