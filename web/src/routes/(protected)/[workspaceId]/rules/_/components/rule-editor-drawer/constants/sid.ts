export const DEFAULT_RULE_SID = "S-1-1-0"

export interface RuleSidPreset {
  value: string
  description: string
}

export const RULE_SID_PRESETS: readonly RuleSidPreset[] = [
  { value: "S-1-1-0", description: "Everyone (incl. local Administrators)" },
  { value: "S-1-5-32-545", description: "Standard Users" },
  { value: "S-1-5-32-544", description: "Local Administrators" },
]
