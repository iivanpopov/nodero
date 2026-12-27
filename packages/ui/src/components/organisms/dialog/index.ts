import { Dialog as VesselDialog } from "@iivanpopov/vessel"

export const { Close, Root, Trigger } = VesselDialog
export { default as Description } from "./description.svelte"
export { default as Popup } from "./popup.svelte"
export { default as Title } from "./title.svelte"
export type {
  DialogClosedBy as ClosedBy,
  DialogCloseProps as CloseProps,
  DialogDescriptionProps as DescriptionProps,
  DialogPopupProps as PopupProps,
  DialogRootProps as RootProps,
  DialogTitleProps as TitleProps,
  DialogTriggerProps as TriggerProps,
} from "./types"
