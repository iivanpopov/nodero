<script lang="ts">
  import { Input } from "@nodero/ui"
  import { tick } from "svelte"

  import { DEFAULT_RULE_SID, RULE_SID_PRESETS } from "../constants/sid.ts"

  interface Props {
    id?: string
    name?: string
    value: string
    onValueChange: (value: string) => void
  }

  let { id, name, value, onValueChange }: Props = $props()

  let focused = $state(false)
  let dismissed = $state(false)
  let highlightedIndex = $state(0)
  let isTyping = $state(false)

  const trimmed = $derived(value.trim().toLowerCase())
  const suggestions = $derived.by(() => {
    if (!isTyping || !trimmed) return RULE_SID_PRESETS
    return RULE_SID_PRESETS.filter(
      (preset) =>
        preset.value.toLowerCase().includes(trimmed) ||
        preset.description.toLowerCase().includes(trimmed),
    )
  })

  const showSuggestions = $derived(focused && !dismissed && suggestions.length > 0)

  const applyPreset = async (sidValue: string) => {
    onValueChange(sidValue)
    isTyping = false
    dismissed = true
    await tick()
  }

  const handleInput = (event: Event) => {
    const target = event.currentTarget as HTMLInputElement
    onValueChange(target.value)
    isTyping = true
    dismissed = false
    highlightedIndex = 0
  }

  const handleKeyDown = (event: KeyboardEvent) => {
    if (event.key === "ArrowDown") {
      if (!showSuggestions) {
        dismissed = false
        highlightedIndex = 0
        event.preventDefault()
        return
      }
      event.preventDefault()
      highlightedIndex = (highlightedIndex + 1) % suggestions.length
    } else if (event.key === "ArrowUp") {
      if (!showSuggestions) return
      event.preventDefault()
      highlightedIndex = (highlightedIndex - 1 + suggestions.length) % suggestions.length
    } else if (event.key === "Enter") {
      if (!showSuggestions) return
      const selected = suggestions[highlightedIndex]
      if (selected) {
        event.preventDefault()
        void applyPreset(selected.value)
      }
    } else if (event.key === "Escape") {
      if (!showSuggestions) return
      event.preventDefault()
      dismissed = true
    }
  }
</script>

<div class="root">
  <Input
    {id}
    {name}
    class="control"
    {value}
    placeholder={DEFAULT_RULE_SID}
    spellcheck="false"
    autocomplete="off"
    role="combobox"
    aria-autocomplete="list"
    aria-expanded={showSuggestions}
    aria-controls={id ? `${id}-suggestions` : undefined}
    oninput={handleInput}
    onkeydown={handleKeyDown}
    onfocus={() => {
      focused = true
      dismissed = false
      isTyping = false
      const idx = RULE_SID_PRESETS.findIndex((preset) => preset.value === value.trim())
      highlightedIndex = idx >= 0 ? idx : 0
    }}
    onblur={() => {
      focused = false
      dismissed = false
      isTyping = false
    }}
  />

  {#if showSuggestions}
    <ul id={id ? `${id}-suggestions` : undefined} class="list" role="listbox">
      {#each suggestions as preset, index (preset.value)}
        <li role="option" aria-selected={index === highlightedIndex}>
          <button
            type="button"
            class="option"
            data-active={index === highlightedIndex ? "" : undefined}
            onmousedown={(event) => {
              event.preventDefault()
              void applyPreset(preset.value)
            }}
          >
            <span class="label">{preset.value}</span>
            <span class="caption">{preset.description}</span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .root {
    position: relative;
    inline-size: 100%;

    :global(.control) {
      font-family: var(--font-mono);
    }
  }

  .list {
    position: absolute;
    inset-block-end: calc(100% + var(--spacing-xs));
    inset-inline: 0;
    z-index: 20;
    display: flex;
    flex-direction: column;
    max-block-size: 14rem;
    padding: var(--spacing-xs);
    margin: 0;
    overflow-y: auto;
    list-style: none;
    background-color: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-overlay);
  }

  .option {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    justify-content: space-between;
    inline-size: 100%;
    padding: var(--spacing-xs) var(--spacing-sm);
    font-size: var(--control-font);
    text-align: start;
    cursor: pointer;
    background: transparent;
    border: 0;
    border-radius: var(--radius-md);

    &:hover,
    &[data-active] {
      background-color: var(--hover-item);
    }
  }

  .label {
    font-family: var(--font-mono);
    color: color-mix(in oklab, var(--brand) 72%, var(--muted-foreground));
    white-space: nowrap;
  }

  .caption {
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
    white-space: nowrap;
  }
</style>
