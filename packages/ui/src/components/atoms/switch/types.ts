import type { SwitchProps as VesselSwitchProps } from "@iivanpopov/vessel"

export type SwitchProps = Omit<VesselSwitchProps, "size"> & {
  size?: "sm" | "md"
}
