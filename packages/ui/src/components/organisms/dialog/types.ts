import type { Snippet } from "svelte"
import type {
  HTMLButtonAttributes,
  HTMLDialogAttributes,
  SvelteHTMLElements,
} from "svelte/elements"

import type { PolymorphicProps } from "../../../internal/types"

export type DialogClosedBy = "any" | "closerequest" | "none"

export interface DialogRootProps {
  id?: string
  closedby?: DialogClosedBy
  children?: Snippet
}

export type DialogTriggerProps = HTMLButtonAttributes & PolymorphicProps

export type DialogPopupProps = HTMLDialogAttributes & PolymorphicProps

export type DialogTitleProps = SvelteHTMLElements["h1"] & PolymorphicProps

export type DialogDescriptionProps = SvelteHTMLElements["p"] & PolymorphicProps

export type DialogCloseProps = Omit<HTMLButtonAttributes, "command"> &
  PolymorphicProps & {
    command?: "close" | "request-close"
  }
