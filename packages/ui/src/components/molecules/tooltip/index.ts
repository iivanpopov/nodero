import { Tooltip as VesselTooltip } from "@iivanpopov/vessel"

export const { Root, Trigger } = VesselTooltip
export { default as Popup } from "./popup.svelte"
export type {
  TooltipPlacement as Placement,
  TooltipPopupProps as PopupProps,
  TooltipRootProps as RootProps,
  TooltipTriggerProps as TriggerProps,
} from "./types"
