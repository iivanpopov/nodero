import type { Snippet } from "svelte"
import type { HTMLAttributes } from "svelte/elements"

export type CodeVariant = "default" | "muted"

export type CodeProps = Omit<HTMLAttributes<HTMLElement>, "children"> & {
  variant?: CodeVariant
  children?: Snippet
}
