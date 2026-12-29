import type { IconDTOBlendEnum } from "#api"

export interface RuleIconColorPreset {
  label: string
  value: string
}

export const RULE_ICON_COLOR_PRESETS: readonly RuleIconColorPreset[] = [
  { label: "White", value: "#ededed" },
  { label: "Muted", value: "#8f8f8f" },
  { label: "Emerald", value: "#3ecf8e" },
  { label: "Blue", value: "#60a5fa" },
  { label: "Amber", value: "#e5b84b" },
  { label: "Red", value: "#e06c75" },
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
