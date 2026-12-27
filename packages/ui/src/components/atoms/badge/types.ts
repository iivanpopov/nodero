import type { PolymorphicProps } from "@iivanpopov/vessel"
import type { HTMLAttributes } from "svelte/elements"

export type BadgeProps = HTMLAttributes<HTMLSpanElement> &
  PolymorphicProps & {
    variant?: "neutral" | "brand" | "danger"
    size?: "sm" | "md"
    mono?: boolean
  }
