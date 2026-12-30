import type { ButtonProps as VesselButtonProps } from "@iivanpopov/vessel"

export type ButtonProps = VesselButtonProps & {
  variant?: "primary" | "secondary" | "ghost" | "danger"
  size?: "sm" | "md" | "lg"
}
