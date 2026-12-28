import type { Snippet } from "svelte"
import type { HTMLAttributes, HTMLButtonAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../internal/types"

export type TooltipPlacement = "top" | "bottom"

export interface TooltipRootProps {
  id?: string
  hideDelay?: number
  offset?: number
  children?: Snippet
}

export type TooltipTriggerProps = HTMLButtonAttributes &
  PolymorphicProps & {
    content: string
    placement?: TooltipPlacement
  }

export type TooltipPopupProps = HTMLAttributes<HTMLDivElement> & PolymorphicProps
