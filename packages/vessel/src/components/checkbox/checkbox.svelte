<script lang="ts">
  import type { CheckboxProps } from "./types"
  import { isActivationKey, isAriaDisabled } from "../../internal/aria"

  let {
    checked = $bindable(false),
    onclick: externalClick,
    onkeydown: externalKeyDown,
    onkeyup: externalKeyUp,
    onchange: externalChange,
    ...external
  }: CheckboxProps = $props()

  let ariaDisabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const handleClick: NonNullable<CheckboxProps["onclick"]> = (event) => {
    if (ariaDisabled) {
      event.preventDefault()
      return
    }
    externalClick?.(event)
  }

  const handleKeyDown: NonNullable<CheckboxProps["onkeydown"]> = (event) => {
    if (ariaDisabled && isActivationKey(event.key)) {
      event.preventDefault()
      return
    }
    externalKeyDown?.(event)
  }

  const handleKeyUp: NonNullable<CheckboxProps["onkeyup"]> = (event) => {
    if (ariaDisabled && event.key === " ") {
      event.preventDefault()
      return
    }
    externalKeyUp?.(event)
  }

  const handleChange: NonNullable<CheckboxProps["onchange"]> = (event) => {
    if (ariaDisabled) {
      event.currentTarget.checked = checked === true
      event.currentTarget.indeterminate = checked === "indeterminate"
      return
    }
    checked = event.currentTarget.checked
    externalChange?.(event)
  }
</script>

<input
  {...external}
  type="checkbox"
  checked={checked === true}
  indeterminate={checked === "indeterminate"}
  onclick={handleClick}
  onkeydown={handleKeyDown}
  onkeyup={handleKeyUp}
  onchange={handleChange}
/>
