import type { IconDTO, IconDTOBlendEnum, IconDTOCollectionEnum } from "#api"
import { DEFAULT_RULE_ICON_BLEND_MODE } from "#routes/(protected)/[workspaceId]/_/constants/rule-icon.ts"

const HEX_COLOR_PATTERN = /^#[0-9a-f]{6}$/

export const buildRuleIcon = (
  collection: IconDTOCollectionEnum,
  name: string,
  color?: string | null,
  blend: IconDTOBlendEnum = DEFAULT_RULE_ICON_BLEND_MODE,
): IconDTO => {
  const normalizedColor = color?.toLowerCase() ?? null
  if (!normalizedColor || !HEX_COLOR_PATTERN.test(normalizedColor)) {
    return { collection, name }
  }
  if (collection === "logos" && blend !== DEFAULT_RULE_ICON_BLEND_MODE) {
    return { collection, name, color: normalizedColor, blend }
  }
  return { collection, name, color: normalizedColor }
}

export const isLightHex = (hex: string): boolean => {
  if (!HEX_COLOR_PATTERN.test(hex)) return false
  const r = Number.parseInt(hex.slice(1, 3), 16)
  const g = Number.parseInt(hex.slice(3, 5), 16)
  const b = Number.parseInt(hex.slice(5, 7), 16)
  return (r * 299 + g * 587 + b * 114) / 1000 >= 150
}
