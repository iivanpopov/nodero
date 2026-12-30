<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements"

  import type { TimeInputInputProps } from "./types"
  import { isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { normalizeTime, stepTime, TIME_PATTERN } from "./time"
  import { getTimeInputContext } from "./time-input.svelte"

  let {
    render,
    placeholder = "HH:MM",
    oninput: externalInput,
    onblur: externalBlur,
    onkeydown: externalKeydown,
    ...external
  }: TimeInputInputProps = $props()

  const ctx = getTimeInputContext()

  let ariaDisabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const handleInput: NonNullable<TimeInputInputProps["oninput"]> = (event) => {
    event.currentTarget.setCustomValidity("")
    ctx.setValue(event.currentTarget.value)
    externalInput?.(event)
  }

  const handleBlur: NonNullable<TimeInputInputProps["onblur"]> = (event) => {
    const normalized = normalizeTime(event.currentTarget.value)
    if (normalized === null) {
      event.currentTarget.setCustomValidity("Enter a time in HH:MM format.")
    } else {
      event.currentTarget.setCustomValidity("")
      if (normalized !== ctx.value) {
        ctx.commit(normalized, event.currentTarget)
      } else if (event.currentTarget.value !== normalized) {
        event.currentTarget.value = normalized
      }
    }
    externalBlur?.(event)
  }

  const handleKeydown: NonNullable<TimeInputInputProps["onkeydown"]> = (event) => {
    if (
      !ctx.pickerDisabled &&
      !ariaDisabled &&
      (event.key === "ArrowUp" || event.key === "ArrowDown")
    ) {
      event.preventDefault()
      const input = event.currentTarget
      const delta = event.key === "ArrowUp" ? 1 : -1
      const caret = input.selectionStart ?? 0
      const editHour = caret <= 2
      ctx.commit(stepTime(ctx.parts, editHour, delta), input)
      input.setSelectionRange(editHour ? 0 : 3, editHour ? 2 : 5)
    }
    externalKeydown?.(event)
  }

  const internal: HTMLInputAttributes = $derived({
    type: "text",
    inputmode: "numeric",
    maxlength: 5,
    autocomplete: "off",
    autocorrect: "off",
    autocapitalize: "none",
    spellcheck: false,
    pattern: TIME_PATTERN,
    placeholder,
    value: ctx.value,
    disabled: ctx.disabled || undefined,
    readonly: ctx.readonly || undefined,
    oninput: handleInput,
    onblur: handleBlur,
    onkeydown: handleKeydown,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <input {...merged} />
{/if}
