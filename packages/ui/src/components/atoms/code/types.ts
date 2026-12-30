import type { Snippet } from "svelte"
import type { HTMLAttributes } from "svelte/elements"

export type CodeProps = Omit<HTMLAttributes<HTMLElement>, "children"> & {
  children?: Snippet
}
