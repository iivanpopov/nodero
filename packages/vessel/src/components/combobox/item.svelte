<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxItemProps } from "./types"
  import { isActivationKey, isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { ComboboxItemState, getComboboxContext, setComboboxItemContext } from "./combobox.svelte"

  const generatedId = $props.id()

  let {
    id: externalId,
    value,
    label,
    keywords = [],
    disabled = false,
    onSelect,
    render,
    children,
    onclick: externalClick,
    onkeydown: externalKeyDown,
    onpointermove: externalPointerMove,
    onmousedown: externalMouseDown,
    ...external
  }: ComboboxItemProps = $props()

  const ctx = getComboboxContext()

  const itemId = $derived(externalId ?? generatedId)
  const isDisabled = $derived(disabled || isAriaDisabled(external["aria-disabled"]))
  const resolvedLabel = $derived(label ?? value)
  const selected = $derived(ctx.value === value)
  const highlighted = $derived(ctx.activeItemId === itemId)
  const visible = $derived(ctx.matchesItem({ value, label: resolvedLabel, keywords }))

  $effect(() => {
    const currentId = itemId
    ctx.registerItem({
      id: currentId,
      value,
      label: resolvedLabel,
      keywords,
      disabled: isDisabled,
    })

    return () => {
      ctx.unregisterItem(currentId)
    }
  })

  const itemState = new ComboboxItemState({
    selected: () => selected,
  })

  setComboboxItemContext(itemState)

  const handleMouseDown: NonNullable<ComboboxItemProps["onmousedown"]> = (event) => {
    // WHY: Keep focus on the search input until click completes so pointer selection does not flicker blur.
    event.preventDefault()
    externalMouseDown?.(event)
  }

  const handlePointerMove: NonNullable<ComboboxItemProps["onpointermove"]> = (event) => {
    if (!isDisabled) {
      ctx.activeItemId = itemId
    }
    externalPointerMove?.(event)
  }

  const handleClick: NonNullable<ComboboxItemProps["onclick"]> = (event) => {
    if (isDisabled) {
      event.preventDefault()
      return
    }
    externalClick?.(event)
    if (event.defaultPrevented) return
    onSelect?.(value)
    ctx.select(value)
  }

  const handleKeyDown: NonNullable<ComboboxItemProps["onkeydown"]> = (event) => {
    if (isDisabled) {
      if (isActivationKey(event.key)) event.preventDefault()
      return
    }
    externalKeyDown?.(event)
    if (event.defaultPrevented) return
    if (isActivationKey(event.key)) {
      event.preventDefault()
      onSelect?.(value)
      ctx.select(value)
    }
  }

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    id: itemId,
    role: "option",
    tabindex: -1,
    class: "vsl-combobox-item",
    hidden: !visible || undefined,
    "aria-selected": selected ? "true" : "false",
    "aria-disabled": isDisabled ? "true" : undefined,
    "data-value": value,
    "data-selected": selected ? "" : undefined,
    "data-highlighted": highlighted ? "" : undefined,
    onmousedown: handleMouseDown,
    onpointermove: handlePointerMove,
    onkeydown: handleKeyDown,
    onclick: handleClick,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {@render children?.()}
  </div>
{/if}

<style>
  @layer vessel {
    :global(.vsl-combobox-item[hidden]) {
      display: none;
    }
  }
</style>
