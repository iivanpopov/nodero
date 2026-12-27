import type { PolymorphicProps } from "@iivanpopov/vessel"
import type { HTMLAttributes } from "svelte/elements"

export type TypographyProps = HTMLAttributes<HTMLElement> &
  PolymorphicProps & {
    variant?: "title" | "heading" | "body" | "caption"
    muted?: boolean
  }
