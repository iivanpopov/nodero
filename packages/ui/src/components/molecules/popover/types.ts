import type { Snippet } from "svelte"
import type { HTMLAttributes, HTMLButtonAttributes, SvelteHTMLElements } from "svelte/elements"

import type { PolymorphicProps } from "../../../internal/types"

export type PopoverMode = "auto" | "manual" | "hint"
export type PopoverSide = "top" | "bottom" | "left" | "right"
export type PopoverAlign = "start" | "center" | "end"

export interface PopoverRootProps {
  id?: string
  mode?: PopoverMode
  children?: Snippet
}

export type PopoverTriggerProps = Omit<HTMLButtonAttributes, "popovertargetaction"> &
  PolymorphicProps & {
    action?: "toggle" | "show" | "hide"
  }

export type PopoverPopupProps = HTMLAttributes<HTMLDivElement> &
  PolymorphicProps & {
    side?: PopoverSide
    align?: PopoverAlign
    sideOffset?: number
  }

export type PopoverTitleProps = SvelteHTMLElements["h2"] & PolymorphicProps

export type PopoverDescriptionProps = SvelteHTMLElements["p"] & PolymorphicProps

export type PopoverCloseProps = HTMLButtonAttributes & PolymorphicProps
