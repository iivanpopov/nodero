import { Popover as VesselPopover } from "@iivanpopov/vessel"

export const { Close, Root, Trigger } = VesselPopover
export { default as Description } from "./description.svelte"
export { default as Popup } from "./popup.svelte"
export { default as Title } from "./title.svelte"
export type {
  PopoverAlign as Align,
  PopoverCloseProps as CloseProps,
  PopoverDescriptionProps as DescriptionProps,
  PopoverMode as Mode,
  PopoverPopupProps as PopupProps,
  PopoverRootProps as RootProps,
  PopoverSide as Side,
  PopoverTitleProps as TitleProps,
  PopoverTriggerProps as TriggerProps,
} from "./types"
