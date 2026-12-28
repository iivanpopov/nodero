import type { IconDTOBlendEnum } from "#api"

export interface RuleIconColorPreset {
  label: string
  value: string
}

export const RULE_ICON_COLOR_PRESETS: readonly RuleIconColorPreset[] = [
  { label: "White", value: "#ffffff" },
  { label: "Muted", value: "#bcbdbc" },
  { label: "Green", value: "#34d59a" },
  { label: "Blue", value: "#7dd3fc" },
  { label: "Yellow", value: "#facc15" },
  { label: "Red", value: "#f26569" },
]

export interface RuleIconBlendOption {
  label: string
  value: IconDTOBlendEnum
}

export const DEFAULT_RULE_ICON_BLEND_MODE: IconDTOBlendEnum = "hard-light"

export const RULE_ICON_BLEND_MODES: readonly RuleIconBlendOption[] = [
  { label: "Hard light", value: "hard-light" },
  { label: "Color", value: "color" },
  { label: "Multiply", value: "multiply" },
  { label: "Screen", value: "screen" },
  { label: "Overlay", value: "overlay" },
  { label: "Mask", value: "mask" },
]
