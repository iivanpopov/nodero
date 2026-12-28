import type { Snippet } from "svelte"
import type { HTMLInputAttributes } from "svelte/elements"

export type InputSize = "sm" | "md" | "lg"
export type InputVariant = "outline" | "ghost"

export type InputProps = Omit<HTMLInputAttributes, "size" | "value" | "children"> & {
  value?: string
  size?: InputSize
  variant?: InputVariant
  render?: Snippet<[Record<string, unknown>]>
}
