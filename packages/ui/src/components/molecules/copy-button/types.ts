import type { Snippet } from "svelte"
import type { HTMLButtonAttributes } from "svelte/elements"

type CopyButtonContentProps =
  | { children?: undefined; copied?: undefined; render?: Snippet<[Record<string, unknown>]> }
  | { children?: Snippet; copied?: Snippet; render?: undefined }

export type CopyButtonProps = HTMLButtonAttributes &
  CopyButtonContentProps & {
    value: string
    variant?: "ghost" | "secondary"
    size?: "sm" | "md"
    label?: string
    copiedLabel?: string
    failedLabel?: string
    timeout?: number
  }
