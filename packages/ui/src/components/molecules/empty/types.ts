import type { PolymorphicProps } from "@iivanpopov/vessel"
import type { Snippet } from "svelte"
import type { HTMLAttributes } from "svelte/elements"

export type EmptyRootProps = HTMLAttributes<HTMLDivElement> &
  PolymorphicProps & {
    variant?: "dashed" | "plain"
  }

export type EmptyIconProps = HTMLAttributes<HTMLDivElement> & {
  children?: Snippet
}

export type EmptyTitleProps = HTMLAttributes<HTMLHeadingElement> & PolymorphicProps

export type EmptyDescriptionProps = HTMLAttributes<HTMLParagraphElement> & PolymorphicProps

export type EmptyActionsProps = HTMLAttributes<HTMLDivElement> & {
  children?: Snippet
}
