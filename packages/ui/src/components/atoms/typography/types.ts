import type { HTMLAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../../internal/types"

export type TypographyProps = HTMLAttributes<HTMLElement> &
  PolymorphicProps & {
    variant?: "title" | "heading" | "body" | "caption"
    muted?: boolean
  }
