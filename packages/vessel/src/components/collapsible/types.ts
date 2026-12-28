import type { HTMLAttributes, HTMLDetailsAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../internal/types"

export type CollapsibleRootProps = Omit<HTMLDetailsAttributes, "open"> &
  PolymorphicProps & {
    open?: boolean
  }

export type CollapsibleTriggerProps = HTMLAttributes<HTMLElement> & PolymorphicProps

export type CollapsibleContentProps = HTMLAttributes<HTMLDivElement> & PolymorphicProps
