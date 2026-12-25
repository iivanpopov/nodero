import type { HTMLButtonAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../internal/types"

export type ButtonProps = HTMLButtonAttributes &
  PolymorphicProps & {
    variant?: "outline" | "ghost"
    size?: "sm" | "md" | "lg"
  }
