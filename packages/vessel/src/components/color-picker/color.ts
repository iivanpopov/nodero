export interface HsvColor {
  readonly h: number
  readonly s: number
  readonly v: number
}

const HEX_SHORT_PATTERN = /^#?([0-9a-f]{3})$/i
const HEX_FULL_PATTERN = /^#?([0-9a-f]{6})$/i
const RGB_FUNC_PATTERN =
  /^rgba?\(\s*([0-9.]+%?)\s*[,\s]\s*([0-9.]+%?)\s*[,\s]\s*([0-9.]+%?)(?:\s*[,/]\s*[0-9.]+%?)?\s*\)$/i
const DISALLOWED_CSS_KEYWORDS = new Set([
  "transparent",
  "currentcolor",
  "inherit",
  "initial",
  "unset",
  "revert",
  "revert-layer",
])

let canvasCtx: CanvasRenderingContext2D | null | undefined

export const clamp = (value: number, min: number, max: number): number =>
  Math.min(max, Math.max(min, value))

export const normalizeHex = (raw: string): string | null => {
  const trimmed = raw.trim()
  const full = HEX_FULL_PATTERN.exec(trimmed)
  if (full) return `#${full[1].toLowerCase()}`
  const short = HEX_SHORT_PATTERN.exec(trimmed)
  if (!short) return null
  const [r, g, b] = short[1].toLowerCase()
  return `#${r}${r}${g}${g}${b}${b}`
}

const parseRgbChannel = (token: string): number | null => {
  if (token.endsWith("%")) {
    const num = Number.parseFloat(token.slice(0, -1))
    if (!Number.isFinite(num)) return null
    return Math.round(clamp(num, 0, 100) * 2.55)
  }
  const num = Number.parseFloat(token)
  if (!Number.isFinite(num)) return null
  return Math.round(clamp(num, 0, 255))
}

const byteToHex = (byte: number): string =>
  clamp(Math.round(byte), 0, 255).toString(16).padStart(2, "0")

const getCanvasContext = (): CanvasRenderingContext2D | null => {
  if (canvasCtx !== undefined) return canvasCtx
  if (typeof document === "undefined") {
    canvasCtx = null
    return null
  }
  const canvas = document.createElement("canvas")
  canvas.width = 1
  canvas.height = 1
  canvasCtx = canvas.getContext("2d", { willReadFrequently: true })
  return canvasCtx
}

export const parseCssColorToHex = (raw: string): string | null => {
  const direct = normalizeHex(raw)
  if (direct) return direct

  const trimmed = raw.trim()
  if (!trimmed) return null
  const lower = trimmed.toLowerCase()
  if (DISALLOWED_CSS_KEYWORDS.has(lower) || lower.includes("var(")) return null

  const rgbMatch = RGB_FUNC_PATTERN.exec(trimmed)
  if (rgbMatch) {
    const r = parseRgbChannel(rgbMatch[1])
    const g = parseRgbChannel(rgbMatch[2])
    const b = parseRgbChannel(rgbMatch[3])
    if (r === null || g === null || b === null) return null
    return `#${byteToHex(r)}${byteToHex(g)}${byteToHex(b)}`
  }

  if (typeof CSS === "undefined" || !CSS.supports("color", trimmed)) return null
  const ctx = getCanvasContext()
  if (!ctx) return null

  ctx.clearRect(0, 0, 1, 1)
  ctx.fillStyle = "#000000"
  ctx.fillStyle = trimmed
  ctx.fillRect(0, 0, 1, 1)
  const [r, g, b, a] = ctx.getImageData(0, 0, 1, 1).data
  if (a === 0) return null
  return `#${byteToHex(r)}${byteToHex(g)}${byteToHex(b)}`
}

export const hexToHsv = (raw: string): HsvColor | null => {
  const hex = normalizeHex(raw)
  if (!hex) return null

  const r = Number.parseInt(hex.slice(1, 3), 16) / 255
  const g = Number.parseInt(hex.slice(3, 5), 16) / 255
  const b = Number.parseInt(hex.slice(5, 7), 16) / 255

  const max = Math.max(r, g, b)
  const min = Math.min(r, g, b)
  const delta = max - min

  let h = 0
  if (delta !== 0) {
    if (max === r) {
      h = ((g - b) / delta) % 6
    } else if (max === g) {
      h = (b - r) / delta + 2
    } else {
      h = (r - g) / delta + 4
    }
    h *= 60
    if (h < 0) h += 360
  }

  const s = max === 0 ? 0 : (delta / max) * 100
  const v = max * 100

  return { h, s, v }
}

export const hsvToHex = (color: HsvColor): string => {
  const h = ((color.h % 360) + 360) % 360
  const s = clamp(color.s, 0, 100) / 100
  const v = clamp(color.v, 0, 100) / 100

  const c = v * s
  const x = c * (1 - Math.abs(((h / 60) % 2) - 1))
  const m = v - c

  let r = 0
  let g = 0
  let b = 0

  if (h < 60) {
    r = c
    g = x
  } else if (h < 120) {
    r = x
    g = c
  } else if (h < 180) {
    g = c
    b = x
  } else if (h < 240) {
    g = x
    b = c
  } else if (h < 300) {
    r = x
    b = c
  } else {
    r = c
    b = x
  }

  return `#${byteToHex((r + m) * 255)}${byteToHex((g + m) * 255)}${byteToHex((b + m) * 255)}`
}
