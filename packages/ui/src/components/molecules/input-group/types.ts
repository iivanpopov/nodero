import type { PolymorphicProps } from "@iivanpopov/vessel"
import type { HTMLAttributes, HTMLInputAttributes } from "svelte/elements"

export type InputGroupSize = "sm" | "md" | "lg"
export type InputGroupVariant = "outline" | "ghost"
export type InputGroupAddonAlign = "start" | "end"

export type InputGroupRootProps = HTMLAttributes<HTMLDivElement> &
  PolymorphicProps & {
    size?: InputGroupSize
    variant?: InputGroupVariant
    invalid?: boolean
    disabled?: boolean
  }

export type InputGroupControlProps = HTMLInputAttributes & PolymorphicProps

export type InputGroupTextProps = HTMLAttributes<HTMLSpanElement> &
  PolymorphicProps & {
    mono?: boolean
    selectable?: boolean
  }

export type InputGroupAddonProps = HTMLAttributes<HTMLDivElement> &
  PolymorphicProps & {
    align?: InputGroupAddonAlign
  }
