<script lang="ts">
  import { tick } from "svelte"

  import type { BuiltinVariableDTO, VariableDTO } from "#api"

  import { extractActiveVarQuery, tokenizePattern } from "../lib/var-pattern.ts"

  interface Props {
    id?: string
    name?: string
    value: string
    builtins: BuiltinVariableDTO[]
    variables: VariableDTO[]
    placeholder?: string
    onValueChange: (value: string) => void
  }

  let {
    id,
    name,
    value,
    builtins,
    variables,
    placeholder = "{{local_appdata}}\\Google\\Chrome\\Application\\chrome.exe",
    onValueChange,
  }: Props = $props()

  let inputEl = $state<HTMLInputElement | null>(null)
  let backdropEl = $state<HTMLDivElement | null>(null)
  let activeQuery = $state<{ start: number; query: string } | null>(null)
  let highlightedIndex = $state(0)
  let focused = $state(false)

  const builtinNames = $derived(new Set(builtins.map((item) => item.name)))
  const userNames = $derived(new Set(variables.map((item) => item.name)))
  const tokens = $derived(tokenizePattern(value, builtinNames, userNames))

  const suggestions = $derived.by(() => {
    if (!activeQuery) return []
    const needle = activeQuery.query.toLowerCase()
    const list: Array<{ name: string; preview: string; kind: "builtin" | "user" }> = []
    for (const item of builtins) {
      if (item.name.includes(needle)) {
        list.push({ name: item.name, preview: item.value, kind: "builtin" })
      }
    }
    for (const item of variables) {
      if (item.name.includes(needle)) {
        const vals = item.values ?? []
        list.push({
          name: item.name,
          preview: vals.length > 1 ? `${vals.length} values` : (vals[0] ?? ""),
          kind: "user",
        })
      }
    }
    return list
  })

  const showSuggestions = $derived(focused && activeQuery !== null && suggestions.length > 0)

  const syncScroll = () => {
    if (inputEl && backdropEl) {
      backdropEl.scrollLeft = inputEl.scrollLeft
    }
  }

  const updateQuery = () => {
    if (!inputEl) return
    const cursor = inputEl.selectionStart ?? value.length
    activeQuery = extractActiveVarQuery(inputEl.value, cursor)
    highlightedIndex = 0
  }

  const handleInput = async (event: Event) => {
    const target = event.currentTarget as HTMLInputElement
    onValueChange(target.value)
    updateQuery()
    await tick()
    syncScroll()
  }

  const applySuggestion = async (varName: string) => {
    if (!inputEl || !activeQuery) return
    const cursor = inputEl.selectionStart ?? value.length
    const nextValue = `${value.slice(0, activeQuery.start)}{{${varName}}}${value.slice(cursor)}`
    const nextCursor = activeQuery.start + varName.length + 4
    onValueChange(nextValue)
    activeQuery = null
    await tick()
    if (!inputEl) return
    inputEl.focus()
    inputEl.setSelectionRange(nextCursor, nextCursor)
    syncScroll()
  }

  const handleKeyDown = (event: KeyboardEvent) => {
    if (!showSuggestions) return
    if (event.key === "ArrowDown") {
      event.preventDefault()
      highlightedIndex = (highlightedIndex + 1) % suggestions.length
    } else if (event.key === "ArrowUp") {
      event.preventDefault()
      highlightedIndex = (highlightedIndex - 1 + suggestions.length) % suggestions.length
    } else if (event.key === "Enter" || event.key === "Tab") {
      const selected = suggestions[highlightedIndex]
      if (selected) {
        event.preventDefault()
        void applySuggestion(selected.name)
      }
    } else if (event.key === "Escape") {
      event.preventDefault()
      activeQuery = null
    }
  }
</script>

<div class="root">
  <div class="wrapper">
    <div class="preview" bind:this={backdropEl} aria-hidden="true">
      {#if value.length === 0}
        <span class="placeholder">{placeholder}</span>
      {:else}
        {#each tokens as token, idx (`${idx}-${token.kind}-${token.text}`)}
          <span class="token" data-kind={token.kind}>{token.text}</span>
        {/each}
      {/if}
    </div>

    <input
      {id}
      {name}
      bind:this={inputEl}
      type="text"
      class="control"
      {value}
      spellcheck="false"
      autocomplete="off"
      role="combobox"
      aria-autocomplete="list"
      aria-expanded={showSuggestions}
      aria-controls={id ? `${id}-suggestions` : undefined}
      oninput={handleInput}
      onscroll={syncScroll}
      onselect={syncScroll}
      onpointermove={(event) => {
        if (event.buttons > 0) syncScroll()
      }}
      onclick={() => {
        updateQuery()
        syncScroll()
      }}
      onkeyup={(event) => {
        if (event.key !== "ArrowDown" && event.key !== "ArrowUp" && event.key !== "Escape") {
          updateQuery()
        }
        syncScroll()
      }}
      onkeydown={handleKeyDown}
      onfocus={() => {
        focused = true
        updateQuery()
      }}
      onblur={() => {
        focused = false
        activeQuery = null
      }}
    />
  </div>

  {#if showSuggestions}
    <ul id={id ? `${id}-suggestions` : undefined} class="list" role="listbox">
      {#each suggestions as suggestion, index (suggestion.name)}
        <li role="option" aria-selected={index === highlightedIndex}>
          <button
            type="button"
            class="option"
            data-active={index === highlightedIndex ? "" : undefined}
            onmousedown={(event) => {
              event.preventDefault()
              void applySuggestion(suggestion.name)
            }}
          >
            <span class="label" data-kind={suggestion.kind}>{`{{${suggestion.name}}}`}</span>
            <span class="caption">{suggestion.preview}</span>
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
  }

  .wrapper {
    position: relative;
    display: grid;
    overflow: hidden;
    background-color: var(--control);
    border: 1px solid var(--border-control);
    border-radius: var(--radius-md);
    transition:
      border-color var(--transition-fast),
      background-color var(--transition-fast);

    &:focus-within {
      border-color: var(--focus-border);
      box-shadow: var(--focus-ring);
    }

    &:hover:not(:focus-within) {
      border-color: var(--border-highlight);
    }
  }

  .preview,
  .control {
    box-sizing: border-box;
    grid-area: 1 / 1;
    inline-size: 100%;
    min-block-size: var(--control-md);
    padding: 0 var(--spacing-sm);
    margin: 0;
    font-family: var(--font-mono);
    font-size: var(--control-font);
    font-size-adjust: none;
    font-style: normal;
    font-weight: 400;
    font-feature-settings: normal;
    font-kerning: none;
    font-variant-ligatures: none;
    line-height: var(--control-md);
    word-spacing: 0;
    letter-spacing: 0;
    white-space: pre;
    scroll-padding: 0;
    scrollbar-width: none;
    border: 0;
    text-rendering: auto;
  }

  .preview {
    overflow: hidden;
    color: var(--foreground);
    pointer-events: none;
  }

  .placeholder {
    color: var(--muted-foreground);
    opacity: 0.7;
  }

  .token {
    padding: 0;
    margin: 0;
    font: inherit;
    letter-spacing: inherit;
    border: 0;

    &[data-kind="builtin"] {
      color: var(--label-foreground);
    }

    &[data-kind="user"] {
      color: color-mix(in oklab, var(--brand) 72%, var(--muted-foreground));
    }

    &[data-kind="wildcard"] {
      color: var(--syntax-wildcard);
    }

    &[data-kind="error"] {
      color: var(--danger);
      text-decoration: underline wavy var(--danger);
    }
  }

  .control {
    overflow-x: auto;
    color: transparent;
    caret-color: var(--foreground);
    outline: none;
    background: transparent;
    border: 0;

    &::-webkit-scrollbar {
      display: none;
    }
  }

  .list {
    position: absolute;
    inset-block-start: calc(100% + var(--spacing-xs));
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

    &[data-kind="builtin"] {
      color: var(--label-foreground);
    }

    &[data-kind="user"] {
      color: color-mix(in oklab, var(--brand) 72%, var(--muted-foreground));
    }
  }

  .caption {
    overflow: hidden;
    text-overflow: ellipsis;
    font-family: var(--font-mono);
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
    white-space: nowrap;
  }
</style>
