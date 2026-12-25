import type { Snippet } from "svelte"

export type {
  DialogCloseProps as AlertDialogCloseProps,
  DialogDescriptionProps as AlertDialogDescriptionProps,
  DialogPopupProps as AlertDialogPopupProps,
  DialogTitleProps as AlertDialogTitleProps,
  DialogTriggerProps as AlertDialogTriggerProps,
} from "../dialog/types"

export interface AlertDialogRootProps {
  id?: string
  closedby?: "closerequest" | "none"
  children?: Snippet
}
