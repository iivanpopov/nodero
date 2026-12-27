import type { Menu } from "@iivanpopov/vessel"

export type MenuAlign = Menu.Align
export type MenuLabelProps = Menu.LabelProps
export type MenuMode = Menu.Mode
export type MenuPopupProps = Menu.PopupProps
export type MenuRootProps = Menu.RootProps
export type MenuSeparatorProps = Menu.SeparatorProps
export type MenuSide = Menu.Side
export type MenuTriggerProps = Menu.TriggerProps

export type MenuItemVariant = "default" | "danger"

export type MenuItemProps = Menu.ItemProps & {
  variant?: MenuItemVariant
}
