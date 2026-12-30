import { createContext } from "svelte"

import type { PopoverRootState } from "../popover/popover.svelte"
import type { TimeParts } from "./time"
import type { TimeInputPart } from "./types"
import { parseTimeParts } from "./time"

export interface TimeInputRootStateOptions {
  readonly popover: PopoverRootState
  readonly value: () => string
  readonly setValue: (next: string) => void
  readonly disabled: () => boolean
  readonly readonly: () => boolean
}

export class TimeInputRootState {
  readonly popover: PopoverRootState
  private readonly options: TimeInputRootStateOptions
  private readonly lists: Partial<Record<TimeInputPart, HTMLElement>> = {}

  constructor(options: TimeInputRootStateOptions) {
    this.popover = options.popover
    this.options = options
  }

  get value(): string {
    return this.options.value()
  }

  get disabled(): boolean {
    return this.options.disabled()
  }

  get readonly(): boolean {
    return this.options.readonly()
  }

  get pickerDisabled(): boolean {
    return this.disabled || this.readonly
  }

  get parts(): TimeParts {
    return parseTimeParts(this.value)
  }

  setValue(next: string): void {
    this.options.setValue(next)
  }

  commit(next: string, input?: HTMLInputElement): void {
    this.options.setValue(next)
    if (input) {
      input.value = next
      input.setCustomValidity("")
    }
  }

  pickPart(part: TimeInputPart, nextValue: string): void {
    if (this.pickerDisabled) return
    const current = this.parts
    if (part === "hour") {
      this.commit(`${nextValue}:${current.minute || "00"}`)
    } else {
      this.commit(`${current.hour || "00"}:${nextValue}`)
    }
  }

  registerList(part: TimeInputPart, element: HTMLElement): () => void {
    this.lists[part] = element
    return () => {
      if (this.lists[part] === element) {
        this.lists[part] = undefined
      }
    }
  }

  scrollSelectedIntoView = (): void => {
    this.lists.hour
      ?.querySelector<HTMLElement>('[aria-selected="true"]')
      ?.scrollIntoView({ block: "center", behavior: "instant" })
    this.lists.minute
      ?.querySelector<HTMLElement>('[aria-selected="true"]')
      ?.scrollIntoView({ block: "center", behavior: "instant" })
  }
}

export interface TimeInputListContext {
  readonly part: () => TimeInputPart
}

export const [getTimeInputContext, setTimeInputContext] = createContext<TimeInputRootState>()
export const [getTimeInputListContext, setTimeInputListContext] =
  createContext<TimeInputListContext>()
