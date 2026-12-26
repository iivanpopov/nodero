import type { HTMLButtonAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../../internal/types"

export type IconButtonProps = HTMLButtonAttributes &
  PolymorphicProps & {
    variant?: "outline" | "ghost"
    size?: "sm" | "md" | "lg"
  }
