<script lang="ts">
  import type { SwitchProps } from "./types"
  import { isActivationKey, isAriaDisabled } from "../../../internal/aria"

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
  class={["nds-switch", external.class]}
  type="checkbox"
  role="switch"
  bind:checked
  onclick={handleClick}
  onkeydown={handleKeyDown}
  onkeyup={handleKeyUp}
  onchange={handleChange}
/>

<style>
  @layer nds {
    :global(.nds-switch) {
      position: relative;
      flex-shrink: 0;
      width: 40px;
      height: 24px;
      appearance: none;
      cursor: pointer;
      background-color: var(--background);
      border: 1px solid var(--border-highlight);
      border-radius: var(--rounded-full);
      transition:
        background-color var(--transition-fast) ease,
        border-color var(--transition-fast) ease;

      &::before {
        position: absolute;
        inset-block-start: 3px;
        inset-inline-start: 3px;
        width: 16px;
        height: 16px;
        content: "";
        background-color: var(--muted-foreground);
        border-radius: var(--rounded-full);
        transition:
          translate var(--transition-fast) ease,
          background-color var(--transition-fast) ease;
      }

      &:hover:not(:disabled, [aria-disabled="true"]) {
        background-color: color-mix(in oklab, var(--foreground) 6%, var(--background));

        &::before {
          background-color: var(--foreground);
        }
      }

      &:checked {
        background-color: var(--brand);
        border-color: var(--brand);

        &::before {
          background-color: var(--background);
          translate: 16px 0;
        }

        &:dir(rtl)::before {
          translate: -16px 0;
        }

        &:hover:not(:disabled, [aria-disabled="true"]) {
          --switch-checked-hover: color-mix(in oklab, var(--brand) 88%, var(--foreground));

          background-color: var(--switch-checked-hover);
          border-color: var(--switch-checked-hover);

          &::before {
            background-color: var(--background);
          }
        }
      }

      &:focus-visible {
        outline: 2px solid var(--border-highlight);
        outline-offset: 2px;
      }

      &:disabled,
      &[aria-disabled="true"] {
        pointer-events: none;
        opacity: 0.5;
      }
    }

    @media (prefers-reduced-motion: reduce) {
      :global(.nds-switch),
      :global(.nds-switch::before) {
        transition: none;
      }
    }
  }
</style>
