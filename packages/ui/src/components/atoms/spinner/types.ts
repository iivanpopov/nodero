import type { HTMLAttributes } from "svelte/elements"

export type SpinnerSize = "sm" | "md"

export type SpinnerProps = HTMLAttributes<HTMLSpanElement> & {
  size?: SpinnerSize
}
