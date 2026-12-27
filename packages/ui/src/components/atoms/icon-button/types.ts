import type { ButtonProps as VesselButtonProps } from "@iivanpopov/vessel"

export type IconButtonProps = VesselButtonProps & {
  variant?: "outline" | "ghost"
  size?: "sm" | "md" | "lg"
}
