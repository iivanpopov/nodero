import type { PolymorphicProps } from "@iivanpopov/vessel"
import type { HTMLAttributes } from "svelte/elements"

export type BadgeProps = HTMLAttributes<HTMLSpanElement> &
  PolymorphicProps & {
    variant?: "default" | "primary" | "danger"
    size?: "sm" | "md"
  }
