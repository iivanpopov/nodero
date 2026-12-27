import { Drawer as VesselDrawer } from "@iivanpopov/vessel"

export const { Close, Root, Trigger } = VesselDrawer
export { Description, Title } from "../dialog"
export { default as Popup } from "./popup.svelte"
export type {
  DrawerCloseProps as CloseProps,
  DrawerDescriptionProps as DescriptionProps,
  DrawerPopupProps as PopupProps,
  DrawerRootProps as RootProps,
  DrawerSide as Side,
  DrawerTitleProps as TitleProps,
  DrawerTriggerProps as TriggerProps,
} from "./types"
