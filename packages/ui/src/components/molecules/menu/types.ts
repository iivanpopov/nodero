import type { HTMLAttributes, HTMLButtonAttributes } from "svelte/elements"

import type { PolymorphicProps } from "../../../internal/types"

export type {
  PopoverAlign as MenuAlign,
  PopoverMode as MenuMode,
  PopoverPopupProps as MenuPopupProps,
  PopoverRootProps as MenuRootProps,
  PopoverSide as MenuSide,
  PopoverTriggerProps as MenuTriggerProps,
} from "../popover/types"

export type MenuItemVariant = "default" | "danger"

export type MenuLabelProps = HTMLAttributes<HTMLDivElement> & PolymorphicProps

export type MenuItemProps = HTMLButtonAttributes &
  PolymorphicProps & {
    variant?: MenuItemVariant
  }

export type MenuSeparatorProps = HTMLAttributes<HTMLHRElement> & PolymorphicProps
