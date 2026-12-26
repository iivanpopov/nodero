<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements"
  import { tick } from "svelte"

  import type { ComboboxInputProps } from "./types"
  import { getNextListIndex } from "../../../internal/list-navigation"
  import { mergeProps } from "../../../internal/merge-props"
  import { getComboboxContext, getVisibleEnabledOptions } from "./context"

  let {
    render,
    onkeydown: externalKeyDown,
    oninput: externalInput,
    ...external
  }: ComboboxInputProps = $props()

  const ctx = getComboboxContext()

  const getOptions = () => {
    const popup = document.querySelector(`#${CSS.escape(ctx.id)}`)
    return getVisibleEnabledOptions(popup)
  }

  const setActive = (option: HTMLElement | undefined) => {
    ctx.activeItemId = option?.id
    option?.scrollIntoView({ block: "nearest" })
  }

  const handleInput: NonNullable<ComboboxInputProps["oninput"]> = async (event) => {
    externalInput?.(event)
    // WHY: Svelte flushes hidden updates on items asynchronously after query changes.
    await tick()
    const options = getOptions()
    if (!options.some((el) => el.id === ctx.activeItemId)) {
      ctx.activeItemId = options[0]?.id
    }
  }

  const handleKeyDown: NonNullable<ComboboxInputProps["onkeydown"]> = (event) => {
    externalKeyDown?.(event)
    if (event.defaultPrevented || event.isComposing) return

    const options = getOptions()
    const currentIndex = options.findIndex((el) => el.id === ctx.activeItemId)
    const nextIndex = getNextListIndex(event, currentIndex, options.length)
    if (nextIndex !== undefined) {
      setActive(options[nextIndex])
      return
    }

    if (event.key === "Enter") {
      const active = options.find((el) => el.id === ctx.activeItemId)
      if (!active) return
      event.preventDefault()
      active.click()
    }
  }

  const internal: HTMLInputAttributes = $derived({
    id: ctx.inputId,
    type: "text",
    role: "combobox",
    class: "nds-combobox-input",
    autocomplete: "off",
    autocorrect: "off",
    autocapitalize: "none",
    spellcheck: false,
    "aria-autocomplete": "list",
    "aria-expanded": ctx.isOpen ? "true" : "false",
    "aria-controls": ctx.listId,
    "aria-activedescendant": ctx.activeItemId,
    oninput: handleInput,
    onkeydown: handleKeyDown,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <input {...merged} bind:value={ctx.query} />
{/if}

<style>
  @layer nds {
    :global(.nds-combobox-input) {
      width: 100%;
      min-block-size: var(--control-sm);
      padding-inline: var(--spacing-sm);
      font: inherit;
      font-size: var(--typography-sm);
      line-height: 1.5;
      color: var(--foreground);
      background-color: var(--background);
      border: 1px solid var(--border);
      border-radius: var(--rounded-md);
      transition: border-color var(--transition-fast);

      &::placeholder {
        color: var(--muted-foreground);
      }

      &:hover:not(:disabled, [aria-disabled="true"], :focus-visible) {
        border-color: var(--border-highlight);
      }

      &:focus-visible {
        border-color: var(--border-highlight);
        outline: 2px solid var(--focus-ring);
        outline-offset: 0;
      }

      &:user-invalid,
      &[aria-invalid="true"] {
        border-color: var(--danger);
      }

      &:disabled,
      &[aria-disabled="true"] {
        pointer-events: none;
        opacity: 0.5;
      }

      @media (pointer: coarse) {
        font-size: max(1rem, 1em);
      }
    }
  }
</style>
