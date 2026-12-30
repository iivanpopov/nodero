<script lang="ts">
  import {
    Button,
    ColorPicker,
    IconButton,
    InputGroup,
    Popover,
    Spinner,
    Tabs,
    Tooltip,
  } from "@nodero/ui"

  import IconCancel from "~icons/hugeicons/cancel-01"
  import IconImage from "~icons/hugeicons/image-01"
  import IconSearch from "~icons/hugeicons/search-01"

  import type { IconDTO, IconDTOBlendEnum, IconDTOCollectionEnum } from "#api"
  import RuleIcon from "#routes/(protected)/[workspaceId]/_/components/rule-icon.svelte"
  import {
    DEFAULT_RULE_ICON_BLEND_MODE,
    RULE_ICON_COLOR_PRESETS,
  } from "#routes/(protected)/[workspaceId]/_/constants/rule-icon.ts"

  import { buildRuleIcon } from "../lib/rule-icon.ts"

  interface Props {
    value: IconDTO | null
    compact?: boolean
    onChange: (value: IconDTO | null) => void
  }

  let { value, compact = false, onChange }: Props = $props()

  const MAX_RESULTS = 72

  let popupEl = $state<HTMLDivElement | null>(null)
  let activeCollection = $state<IconDTOCollectionEnum>("logos")
  let selectedColor = $state<string | null>(null)
  let selectedBlendMode = $state<IconDTOBlendEnum>(DEFAULT_RULE_ICON_BLEND_MODE)
  let hoveredName = $state<string | null>(null)
  let query = $state("")
  let indexes = $state<Partial<Record<IconDTOCollectionEnum, string[]>>>({})
  let loading = $state<Partial<Record<IconDTOCollectionEnum, boolean>>>({})
  let loadErrors = $state<Partial<Record<IconDTOCollectionEnum, string>>>({})

  const isCustomColor = $derived(
    selectedColor !== null &&
      !RULE_ICON_COLOR_PRESETS.some((preset) => preset.value === selectedColor),
  )

  const footerLabel = $derived(hoveredName ?? value?.name ?? "")

  const filtered = $derived.by(() => {
    const names = indexes[activeCollection]
    if (!names) return []
    const needle = query.trim().toLowerCase()
    if (!needle) return names.slice(0, MAX_RESULTS)
    const matches: string[] = []
    for (const name of names) {
      if (name.includes(needle)) {
        matches.push(name)
        if (matches.length >= MAX_RESULTS) break
      }
    }
    return matches
  })

  const searchPlaceholder = $derived(
    activeCollection === "logos" ? "Search logos…" : "Search icons…",
  )

  const loadIndex = async (collection: IconDTOCollectionEnum) => {
    if (indexes[collection] !== undefined || loading[collection]) return
    loading = { ...loading, [collection]: true }
    loadErrors = { ...loadErrors, [collection]: "" }
    try {
      const response = await fetch(`/icons/${collection}/index.json`)
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}`)
      }
      const names = (await response.json()) as string[]
      indexes = { ...indexes, [collection]: names }
    } catch {
      loadErrors = { ...loadErrors, [collection]: "Failed to load icon index." }
    } finally {
      loading = { ...loading, [collection]: false }
    }
  }

  const openPickerState = () => {
    const initialCollection: IconDTOCollectionEnum = value?.collection ?? "logos"
    activeCollection = initialCollection
    selectedColor = initialCollection === "hugeicons" ? (value?.color ?? null) : null
    selectedBlendMode = value?.blend ?? DEFAULT_RULE_ICON_BLEND_MODE
    query = ""
    hoveredName = null
    void loadIndex(initialCollection)
  }

  const handleToggle = (event: ToggleEvent) => {
    if (event.newState === "open") {
      openPickerState()
    }
  }

  const setActiveCollection = (next: string) => {
    const collection: IconDTOCollectionEnum = next === "hugeicons" ? "hugeicons" : "logos"
    activeCollection = collection
    hoveredName = null
    void loadIndex(collection)
  }

  const setColor = (color: string | null) => {
    const normalized = color?.toLowerCase() ?? null
    selectedColor = normalized
    if (value?.collection === "hugeicons") {
      onChange(buildRuleIcon(value.collection, value.name, normalized, selectedBlendMode))
    }
  }

  const selectIcon = (collection: IconDTOCollectionEnum, name: string) => {
    const color = collection === "hugeicons" ? selectedColor : null
    onChange(buildRuleIcon(collection, name, color, selectedBlendMode))
    popupEl?.hidePopover()
  }

  const clearIcon = () => {
    selectedColor = null
    selectedBlendMode = DEFAULT_RULE_ICON_BLEND_MODE
    onChange(null)
    hoveredName = null
    popupEl?.hidePopover()
  }
</script>

{#snippet results(collection: IconDTOCollectionEnum)}
  {#if loading[collection]}
    <div class="status" role="status">
      <Spinner size="sm" />
      Loading…
    </div>
  {:else if loadErrors[collection]}
    <p class="error" role="alert">{loadErrors[collection]}</p>
  {:else if filtered.length === 0}
    <p class="empty">No matching icons.</p>
  {:else}
    <div
      class="grid"
      data-collection={collection}
      role="listbox"
      tabindex="-1"
      aria-label={collection === "logos" ? "Logo icons" : "Icons"}
      onpointerleave={() => (hoveredName = null)}
    >
      {#each filtered as name (name)}
        <button
          type="button"
          role="option"
          class="option"
          aria-selected={value?.collection === collection && value.name === name}
          aria-label={name}
          onpointerenter={() => (hoveredName = name)}
          onfocus={() => (hoveredName = name)}
          onblur={() => (hoveredName = null)}
          onclick={() => selectIcon(collection, name)}
        >
          <RuleIcon
            size="lg"
            icon={buildRuleIcon(
              collection,
              name,
              collection === "hugeicons" ? selectedColor : null,
              selectedBlendMode,
            )}
          />
        </button>
      {/each}
    </div>
  {/if}
{/snippet}

{#snippet triggerControl(props: Record<string, unknown>)}
  {#if compact}
    <IconButton
      {...props}
      variant="secondary"
      size="md"
      aria-label={value ? `Change icon (${value.name})` : "Pick icon"}
      class="compact-trigger"
    >
      {#if value}
        <RuleIcon icon={value} size="sm" />
      {:else}
        <IconImage aria-hidden="true" />
      {/if}
    </IconButton>
  {:else}
    <Button {...props} variant="secondary" size="sm">
      {#if value}
        <RuleIcon icon={value} size="sm" />
        <span class="label">{value.name}</span>
      {:else}
        <IconImage aria-hidden="true" />
        <span class="label">Pick icon</span>
      {/if}
    </Button>
  {/if}
{/snippet}

{#snippet pickerContent()}
  <Tabs.Root bind:value={() => activeCollection, setActiveCollection}>
    <div class="header">
      <Tabs.List aria-label="Icon collection" class="segments">
        <Tabs.Tab value="logos" class="segment">Logos</Tabs.Tab>
        <Tabs.Tab value="hugeicons" class="segment">Icons</Tabs.Tab>
      </Tabs.List>

      <InputGroup.Root class="search">
        <IconSearch class="search-icon" aria-hidden="true" />
        <InputGroup.Control
          type="text"
          placeholder={searchPlaceholder}
          bind:value={query}
          aria-label="Search icons"
        />
        {#if query}
          <InputGroup.Addon align="end">
            <Tooltip.Trigger content="Clear search">
              {#snippet render(tooltipProps)}
                <IconButton
                  {...tooltipProps}
                  variant="ghost"
                  size="sm"
                  aria-label="Clear search"
                  onclick={() => (query = "")}
                >
                  <IconCancel aria-hidden="true" />
                </IconButton>
              {/snippet}
            </Tooltip.Trigger>
          </InputGroup.Addon>
        {/if}
      </InputGroup.Root>

      {#if activeCollection === "hugeicons"}
        <div class="colors" role="group" aria-label="Icon color">
          {#each RULE_ICON_COLOR_PRESETS as preset (preset.value)}
            <button
              type="button"
              class="swatch"
              style={`--swatch: ${preset.value}`}
              aria-pressed={selectedColor === preset.value}
              aria-label={preset.label}
              onclick={() => setColor(selectedColor === preset.value ? null : preset.value)}
            ></button>
          {/each}
          <span class="divider" aria-hidden="true"></span>
          <Popover.Root>
            <Tooltip.Trigger content="Custom color">
              {#snippet render(tooltipProps)}
                <Popover.Trigger {...tooltipProps}>
                  {#snippet render(colorProps)}
                    <button
                      {...colorProps}
                      type="button"
                      class="wheel"
                      aria-label="Custom icon color"
                      aria-pressed={isCustomColor}
                    >
                      {#if isCustomColor && selectedColor}
                        <span class="dot" style={`--swatch: ${selectedColor}`}></span>
                      {/if}
                    </button>
                  {/snippet}
                </Popover.Trigger>
              {/snippet}
            </Tooltip.Trigger>
            <Popover.Popup side="bottom" align="end">
              <div class="picker">
                <ColorPicker.Root
                  value={selectedColor ?? "#3ecf8e"}
                  onValueChange={(next) => setColor(next)}
                >
                  <ColorPicker.Area />
                  <ColorPicker.Hue />
                  <ColorPicker.Input />
                </ColorPicker.Root>
              </div>
            </Popover.Popup>
          </Popover.Root>
        </div>
      {/if}
    </div>

    <Tabs.Panel value="logos">
      {#if activeCollection === "logos"}
        {@render results("logos")}
      {/if}
    </Tabs.Panel>

    <Tabs.Panel value="hugeicons">
      {#if activeCollection === "hugeicons"}
        {@render results("hugeicons")}
      {/if}
    </Tabs.Panel>
  </Tabs.Root>

  <div class="footer">
    <span class="meta">{footerLabel}</span>
    {#if value}
      <Button variant="ghost" size="sm" class="remove" onclick={clearIcon}>Remove</Button>
    {/if}
  </div>
{/snippet}

<div class="root">
  <Popover.Root>
    <Tooltip.Trigger content={value ? value.name : "Pick icon"}>
      {#snippet render(tooltipProps)}
        <Popover.Trigger {...tooltipProps} render={triggerControl} />
      {/snippet}
    </Tooltip.Trigger>

    <Popover.Popup side="bottom" align="start" class="picker-popup" ontoggle={handleToggle}>
      {#snippet render(popupProps)}
        <div {...popupProps} bind:this={popupEl}>
          {@render pickerContent()}
        </div>
      {/snippet}
    </Popover.Popup>
  </Popover.Root>

  {#if value && !compact}
    <Tooltip.Trigger content="Clear icon">
      {#snippet render(tooltipProps)}
        <IconButton
          {...tooltipProps}
          variant="ghost"
          size="sm"
          aria-label="Clear icon"
          onclick={clearIcon}
        >
          <IconCancel aria-hidden="true" />
        </IconButton>
      {/snippet}
    </Tooltip.Trigger>
  {/if}
</div>

<style>
  .root {
    display: inline-flex;
    gap: var(--spacing-xs);
    align-items: center;

    :global(.nds-button) {
      flex-shrink: 0;
      width: auto;
    }

    :global(.compact-trigger) {
      inline-size: var(--control-md);
      block-size: var(--control-md);
    }
  }

  .label {
    max-inline-size: 10rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  :global(.nds-popover-popup.picker-popup) {
    gap: 0;
    inline-size: 298px;
    max-inline-size: calc(100dvw - var(--spacing-lg));
    min-block-size: min(16rem, calc(100dvh - var(--spacing-lg)));
    max-block-size: calc(100% - var(--vessel-popover-offset) - var(--spacing-sm));
    padding: 0;
    position-try-order: most-block-size;

    :global(.nds-tabs) {
      gap: 0;
    }

    :global(.nds-tabs-list.segments) {
      display: flex;
      inline-size: 100%;
      block-size: 32px;
      padding: 3px;
      background-color: var(--background);
      border: 1px solid var(--border);
      border-radius: var(--radius-md);
    }

    :global(.nds-tabs-tab.segment) {
      flex: 1;
      justify-content: center;
      min-block-size: 24px;
      font-size: var(--typography-sm);
      color: var(--muted-foreground);
      border-radius: var(--radius-sm);

      &:hover:not([aria-disabled="true"]) {
        color: var(--foreground);
      }

      &[aria-selected="true"] {
        color: var(--foreground);
        background-color: var(--surface);
      }
    }

    :global(.nds-input-group.search) {
      gap: var(--spacing-xs);
      min-block-size: var(--control-md);
      padding-inline-start: var(--spacing-sm);
      border-radius: var(--radius-md);
    }

    :global(.search-icon) {
      flex-shrink: 0;
      font-size: var(--icon-sm);
      color: var(--muted-foreground);
    }
  }

  .header {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-sm);
    padding: var(--spacing-sm);
    border-block-end: 1px solid var(--border);
  }

  .colors {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    padding-block-start: 2px;
  }

  .swatch {
    flex-shrink: 0;
    inline-size: 18px;
    block-size: 18px;
    padding: 0;
    cursor: pointer;
    background-color: var(--swatch);
    border: 0;
    border-radius: var(--radius-full);
    transition: scale var(--transition-fast);

    &:hover {
      scale: 1.08;
    }

    &[aria-pressed="true"] {
      box-shadow:
        0 0 0 2px var(--surface),
        0 0 0 4px var(--foreground);
    }

    &:focus-visible {
      outline: 2px solid transparent;
      box-shadow: var(--focus-ring);
    }
  }

  .divider {
    flex-shrink: 0;
    inline-size: 1px;
    block-size: 16px;
    background-color: var(--border);
  }

  .wheel {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    inline-size: 18px;
    block-size: 18px;
    padding: 0;
    cursor: pointer;
    background: var(--color-picker-wheel-gradient);
    border: 0;
    border-radius: var(--radius-full);
    transition: scale var(--transition-fast);

    &:hover {
      scale: 1.08;
    }

    &[aria-pressed="true"] {
      box-shadow:
        0 0 0 2px var(--surface),
        0 0 0 4px var(--foreground);
    }

    &:focus-visible {
      outline: 2px solid transparent;
      box-shadow: var(--focus-ring);
    }
  }

  .dot {
    inline-size: 8px;
    block-size: 8px;
    background-color: var(--swatch);
    border-radius: var(--radius-full);
  }

  .picker {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-sm);
    inline-size: 14rem;
  }

  .status {
    display: flex;
    gap: var(--spacing-xs);
    align-items: center;
    justify-content: center;
    min-block-size: 12rem;
    padding: var(--spacing-md);
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
  }

  .error {
    padding: var(--spacing-md);
    font-size: var(--typography-sm);
    color: var(--danger);
  }

  .empty {
    min-block-size: 8rem;
    padding: var(--spacing-lg);
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
    text-align: center;
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(6, minmax(0, 1fr));
    gap: 6px;
    max-block-size: 224px;
    padding: var(--spacing-sm);
    overflow: hidden auto;
    overscroll-behavior: contain;
  }

  .option {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    inline-size: 100%;
    aspect-ratio: 1;
    padding: 0;
    color: var(--foreground);
    cursor: pointer;
    background: transparent;
    border: 1px solid transparent;
    border-radius: var(--radius-md);
    transition:
      background-color var(--transition-fast),
      border-color var(--transition-fast);

    &:hover {
      background-color: var(--hover);
    }

    &[aria-selected="true"] {
      background-color: var(--brand-tint);
      border-color: var(--brand-border);
    }

    &:focus-visible {
      outline: 2px solid transparent;
      box-shadow: var(--focus-ring);
    }
  }

  .grid[data-collection="logos"] .option:not(:hover, [aria-selected="true"]) {
    background-color: var(--hover);
  }

  .footer {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    justify-content: space-between;
    min-block-size: 36px;
    padding-inline: var(--spacing-md);
    border-block-start: 1px solid var(--border);

    :global(.remove) {
      flex-shrink: 0;
      width: auto;
      min-block-size: 24px;
      padding-inline: var(--spacing-xs);
      font-size: 0.75rem;
    }
  }

  .meta {
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: 0.75rem;
    color: var(--muted-foreground);
    white-space: nowrap;
  }
</style>
