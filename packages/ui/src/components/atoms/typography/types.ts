import type { PolymorphicProps } from "@iivanpopov/vessel"
import type { HTMLAttributes } from "svelte/elements"

export type TypographyVariant = "title" | "heading" | "body" | "description" | "caption"

export type TypographyProps = HTMLAttributes<HTMLElement> &
  PolymorphicProps & {
    variant?: TypographyVariant
  }
