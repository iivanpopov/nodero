import type { ButtonProps as VesselButtonProps } from "@iivanpopov/vessel"

export type ButtonProps = VesselButtonProps & {
  variant?: "brand" | "outline" | "ghost" | "danger"
  size?: "sm" | "md" | "lg"
}
