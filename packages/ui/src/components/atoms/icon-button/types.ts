import type { ButtonProps as VesselButtonProps } from "@iivanpopov/vessel"

export type IconButtonProps = VesselButtonProps & {
  variant?: "secondary" | "ghost"
  size?: "sm" | "md" | "lg"
}
