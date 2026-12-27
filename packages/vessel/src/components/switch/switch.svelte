<script lang="ts">
  import type { SwitchProps } from "./types"
  import { isActivationKey, isAriaDisabled } from "../../internal/aria"

  let {
    checked = $bindable(false),
    onclick: externalClick,
    onkeydown: externalKeyDown,
    onkeyup: externalKeyUp,
    onchange: externalChange,
    ...external
  }: SwitchProps = $props()

  let ariaDisabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const handleClick: NonNullable<SwitchProps["onclick"]> = (event) => {
    if (ariaDisabled) {
      event.preventDefault()
      return
    }
    externalClick?.(event)
  }

  const handleKeyDown: NonNullable<SwitchProps["onkeydown"]> = (event) => {
    if (ariaDisabled && isActivationKey(event.key)) {
      event.preventDefault()
      return
    }
    externalKeyDown?.(event)
  }

  const handleKeyUp: NonNullable<SwitchProps["onkeyup"]> = (event) => {
    if (ariaDisabled && event.key === " ") {
      event.preventDefault()
      return
    }
    externalKeyUp?.(event)
  }

  const handleChange: NonNullable<SwitchProps["onchange"]> = (event) => {
    if (ariaDisabled) {
      event.currentTarget.checked = Boolean(checked)
      return
    }
    externalChange?.(event)
  }
</script>

<input
  {...external}
  type="checkbox"
  role="switch"
  bind:checked
  onclick={handleClick}
  onkeydown={handleKeyDown}
  onkeyup={handleKeyUp}
  onchange={handleChange}
/>
