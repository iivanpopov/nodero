import type { Snippet } from "svelte"
import type { HTMLAttributes, HTMLButtonAttributes, HTMLDialogAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../../internal/types"

export type {
  DialogDescriptionProps as DrawerDescriptionProps,
  DialogTitleProps as DrawerTitleProps,
} from "../dialog/types"

export type DrawerSide = "left" | "right"

export interface DrawerRootProps {
  id?: string
  side?: DrawerSide
  open?: boolean
  onOpenChange?: (open: boolean) => void
  children?: Snippet
}

export type DrawerTriggerProps = HTMLButtonAttributes & PolymorphicProps

export type DrawerPopupProps = HTMLDialogAttributes & PolymorphicProps

export type DrawerCloseProps = HTMLButtonAttributes & PolymorphicProps

export type DrawerHeaderProps = HTMLAttributes<HTMLDivElement> & PolymorphicProps
