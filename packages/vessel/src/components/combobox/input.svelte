<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements"
  import { tick } from "svelte"

  import type { ComboboxInputProps } from "./types"
  import { getNextListIndex } from "../../internal/list-navigation"
  import { mergeProps } from "../../internal/merge-props"
  import { getComboboxContext, getVisibleEnabledOptions } from "./combobox.svelte"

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
    ctx.query = event.currentTarget.value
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
    value: ctx.query,
    role: "combobox",
    autocomplete: "off",
    autocorrect: "off",
    autocapitalize: "none",
    spellcheck: false,
    "aria-autocomplete": "list",
    "aria-expanded": ctx.open ? "true" : "false",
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
  <input {...merged} />
{/if}
