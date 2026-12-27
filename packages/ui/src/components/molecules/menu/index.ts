import { Menu as VesselMenu } from "@iivanpopov/vessel"

export const { Root, Trigger } = VesselMenu
export { default as Item } from "./item.svelte"
export { default as Label } from "./label.svelte"
export { default as Popup } from "./popup.svelte"
export { default as Separator } from "./separator.svelte"
export type {
  MenuAlign as Align,
  MenuItemProps as ItemProps,
  MenuItemVariant as ItemVariant,
  MenuLabelProps as LabelProps,
  MenuMode as Mode,
  MenuPopupProps as PopupProps,
  MenuRootProps as RootProps,
  MenuSeparatorProps as SeparatorProps,
  MenuSide as Side,
  MenuTriggerProps as TriggerProps,
} from "./types"
