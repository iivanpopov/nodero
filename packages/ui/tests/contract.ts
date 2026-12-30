import type { Component } from "svelte"
import type { Attachment } from "svelte/attachments"
import { describe, expect } from "vite-plus/test"

export const SVELTE_API_CLASS = "test-api-class"
export const SVELTE_API_CONDITIONAL_CLASS = "test-api-cond"
export const SVELTE_API_STYLE = "letter-spacing: 0.02em"
export const SVELTE_API_CSS_VAR = "--test-api-token"

export type AttachmentLog = Record<string, HTMLElement | undefined>

export interface ContractVariant<Props extends object> {
  readonly mode: "default" | "polymorphic"
  readonly component: Component<Props>
}

export const createAttachmentTracker =
  (log?: AttachmentLog) =>
  (part: string): Attachment<HTMLElement> =>
  (node) => {
    if (log) log[part] = node
    return () => {
      if (log && log[part] === node) log[part] = undefined
    }
  }

export const resolveToken = (property: "color" | "fontSize" | "fontFamily", token: string) => {
  const probe = document.createElement("span")
  probe.style[property] = `var(${token})`
  document.body.append(probe)
  const value = getComputedStyle(probe)[property]
  probe.remove()
  return value
}

export const expectSvelteApi = (element: Element, part: string, attachments: AttachmentLog) => {
  const htmlEl = element as HTMLElement
  expect(htmlEl.classList.contains(SVELTE_API_CLASS), `${part}: class`).toBe(true)
  expect(
    htmlEl.classList.contains(SVELTE_API_CONDITIONAL_CLASS),
    `${part}: conditional class`,
  ).toBe(true)
  expect(htmlEl.style.letterSpacing, `${part}: inline style`).toBe("0.02em")
  expect(
    getComputedStyle(htmlEl).getPropertyValue(SVELTE_API_CSS_VAR).trim(),
    `${part}: --style-prop`,
  ).toBe(part)
  expect(attachments[part], `${part}: @attach`).toBe(htmlEl)
}

export const expectAttachmentsCleared = (parts: readonly string[], attachments: AttachmentLog) => {
  parts.forEach((part) => {
    expect(attachments[part], `${part}: @attach cleanup`).toBeUndefined()
  })
}

export const describeContract = <Props extends object>(
  variants: {
    readonly default: Component<Props>
    readonly polymorphic: Component<Props>
  },
  suite: (variant: ContractVariant<Props>) => void,
) => {
  const entries: ReadonlyArray<ContractVariant<Props>> = [
    { mode: "default", component: variants.default },
    { mode: "polymorphic", component: variants.polymorphic },
  ]

  entries.forEach((variant) => {
    describe(variant.mode, () => {
      suite(variant)
    })
  })
}
