import type { HTMLButtonAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../internal/types"

export type ButtonProps = HTMLButtonAttributes &
  PolymorphicProps & {
    variant?: "outline" | "ghost" | "danger"
    size?: "sm" | "md" | "lg"
    loading?: boolean
  }
