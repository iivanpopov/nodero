package domain

import (
	"fmt"
	"regexp"
	"strings"

	"server/internal/core/apperr"
)

type IconCollection string

const (
	IconCollectionLogos     IconCollection = "logos"
	IconCollectionHugeicons IconCollection = "hugeicons"
)

type IconBlendMode string

const (
	IconBlendHardLight IconBlendMode = "hard-light"
	IconBlendColor     IconBlendMode = "color"
	IconBlendMultiply  IconBlendMode = "multiply"
	IconBlendScreen    IconBlendMode = "screen"
	IconBlendOverlay   IconBlendMode = "overlay"
	IconBlendMask      IconBlendMode = "mask"
)

const MaxIconNameLen = 64

var (
	iconNameRegex  = regexp.MustCompile(`^[a-z0-9-]+$`)
	iconColorRegex = regexp.MustCompile(`^#[0-9a-f]{6}$`)

	ErrInvalidIcon = fmt.Errorf("%w: invalid icon", apperr.ErrInvalidArgument)
)

type Icon struct {
	Collection IconCollection `json:"collection"`
	Name       string         `json:"name"`
	Color      *string        `json:"color,omitempty"`
	Blend      *IconBlendMode `json:"blend,omitempty"`
}

func (ic *Icon) Normalize() {
	if ic == nil {
		return
	}
	ic.Name = strings.TrimSpace(ic.Name)
	if ic.Color != nil {
		color := strings.ToLower(strings.TrimSpace(*ic.Color))
		if color == "" {
			ic.Color = nil
		} else {
			ic.Color = &color
		}
	}
	if ic.Color == nil || ic.Collection != IconCollectionLogos {
		ic.Blend = nil
	} else if ic.Blend != nil && *ic.Blend == IconBlendHardLight {
		ic.Blend = nil
	}
}

func (ic Icon) Validate() error {
	switch ic.Collection {
	case IconCollectionLogos, IconCollectionHugeicons:
	default:
		return fmt.Errorf("%w: unsupported collection %q", ErrInvalidIcon, ic.Collection)
	}
	if ic.Name == "" || len(ic.Name) > MaxIconNameLen || !iconNameRegex.MatchString(ic.Name) {
		return fmt.Errorf("%w: name %q must match ^[a-z0-9-]+$ and be 1..%d characters", ErrInvalidIcon, ic.Name, MaxIconNameLen)
	}
	if ic.Color != nil && !iconColorRegex.MatchString(*ic.Color) {
		return fmt.Errorf("%w: color %q must match ^#[0-9a-f]{6}$", ErrInvalidIcon, *ic.Color)
	}
	if ic.Blend != nil {
		if ic.Color == nil {
			return fmt.Errorf("%w: blend requires color", ErrInvalidIcon)
		}
		if ic.Collection != IconCollectionLogos {
			return fmt.Errorf("%w: blend is only supported for logos icons", ErrInvalidIcon)
		}
		switch *ic.Blend {
		case IconBlendHardLight, IconBlendColor, IconBlendMultiply, IconBlendScreen, IconBlendOverlay, IconBlendMask:
		default:
			return fmt.Errorf("%w: unsupported blend mode %q", ErrInvalidIcon, *ic.Blend)
		}
	}
	return nil
}
