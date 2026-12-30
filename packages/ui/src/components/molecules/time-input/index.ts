import { TimeInput as VesselTimeInput } from "@iivanpopov/vessel"

export const {
  Root,
  HOURS,
  MINUTES,
  normalizeTime,
  padTimeUnit,
  parseTimeParts,
  stepTime,
  TIME_PATTERN,
} = VesselTimeInput

export { default as Group } from "./group.svelte"
export { default as Input } from "./input.svelte"
export { default as List } from "./list.svelte"
export { default as Option } from "./option.svelte"
export { default as Popup } from "./popup.svelte"
export { default as Trigger } from "./trigger.svelte"
export type {
  TimeInputAlign as Align,
  TimeInputGroupProps as GroupProps,
  TimeInputInputProps as InputProps,
  TimeInputListProps as ListProps,
  TimeInputMode as Mode,
  TimeInputOptionProps as OptionProps,
  TimeInputPart as Part,
  TimeInputPopupProps as PopupProps,
  TimeInputRootProps as RootProps,
  TimeInputSide as Side,
  TimeInputTriggerProps as TriggerProps,
} from "./types"
