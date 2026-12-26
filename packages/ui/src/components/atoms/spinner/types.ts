import type { HTMLAttributes } from "svelte/elements"

export type SpinnerSize = "sm" | "md" | "lg"

export type SpinnerProps = HTMLAttributes<HTMLSpanElement> & {
  size?: SpinnerSize
}
