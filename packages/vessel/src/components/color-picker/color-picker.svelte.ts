import { createContext } from "svelte"

import type { HsvColor } from "./color"
import { clamp, hexToHsv, hsvToHex, normalizeHex, parseCssColorToHex } from "./color"

export interface ColorPickerRootStateOptions {
  readonly value: () => string
  readonly setValue: (hex: string) => void
}

const DEFAULT_HSV: HsvColor = { h: 158, s: 76, v: 84 }

export class ColorPickerRootState {
  private readonly options: ColorPickerRootStateOptions
  private lastSyncedHex: string | null = null
  private hsvState = $state<HsvColor>(DEFAULT_HSV)

  constructor(options: ColorPickerRootStateOptions) {
    this.options = options
    const initial = hexToHsv(options.value())
    if (initial) {
      this.hsvState = initial
      this.lastSyncedHex = normalizeHex(options.value())
    }
  }

  syncFromExternal(externalValue: string): void {
    const normalized = normalizeHex(externalValue)
    if (!normalized || normalized === this.lastSyncedHex) return
    const next = hexToHsv(normalized)
    if (!next) return
    // WHY: Preserve hue when moving to achromatic colors so the hue slider does not jump.
    const preserveHue = next.s === 0 || next.v === 0
    this.hsvState = preserveHue ? { ...next, h: this.hsvState.h } : next
    this.lastSyncedHex = normalized
  }

  get value(): string {
    return normalizeHex(this.options.value()) ?? hsvToHex(this.hsvState)
  }

  get hsv(): HsvColor {
    return this.hsvState
  }

  get hue(): number {
    return Math.round(this.hsvState.h)
  }

  get saturation(): number {
    return Math.round(this.hsvState.s)
  }

  get brightness(): number {
    return Math.round(this.hsvState.v)
  }

  get hueColor(): string {
    return `hsl(${this.hue} 100% 50%)`
  }

  setHsv(partial: Partial<HsvColor>): void {
    const next: HsvColor = {
      h: partial.h === undefined ? this.hsvState.h : clamp(partial.h, 0, 360),
      s: partial.s === undefined ? this.hsvState.s : clamp(partial.s, 0, 100),
      v: partial.v === undefined ? this.hsvState.v : clamp(partial.v, 0, 100),
    }
    this.hsvState = next
    const hex = hsvToHex(next)
    this.lastSyncedHex = hex
    this.options.setValue(hex)
  }

  setHex(raw: string): boolean {
    const normalized = parseCssColorToHex(raw)
    if (!normalized) return false
    const next = hexToHsv(normalized)
    if (!next) return false
    const preserveHue = next.s === 0 || next.v === 0
    this.hsvState = preserveHue ? { ...next, h: this.hsvState.h } : next
    this.lastSyncedHex = normalized
    this.options.setValue(normalized)
    return true
  }
}

export const [getColorPickerContext, setColorPickerContext] = createContext<ColorPickerRootState>()
