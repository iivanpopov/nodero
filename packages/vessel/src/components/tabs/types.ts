import type { HTMLAttributes, HTMLButtonAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../internal/types"

export type TabsRootProps = HTMLAttributes<HTMLDivElement> &
  PolymorphicProps & {
    value?: string
    onValueChange?: (value: string) => void
  }

export type TabsListProps = HTMLAttributes<HTMLDivElement> & PolymorphicProps

export type TabsTabProps = Omit<HTMLButtonAttributes, "value"> &
  PolymorphicProps & {
    value: string
  }

export type TabsPanelProps = HTMLAttributes<HTMLDivElement> &
  PolymorphicProps & {
    value: string
  }
