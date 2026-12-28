<script lang="ts">
  import { Button, ColorPicker, IconButton, Input, Popover, Spinner, Tabs } from "@nodero/ui"

  import IconCancel from "~icons/hugeicons/cancel-01"
  import IconImage from "~icons/hugeicons/image-01"
  import IconCheck from "~icons/hugeicons/tick-02"

  import type { IconDTO, IconDTOBlendEnum, IconDTOCollectionEnum } from "#api"

  import {
    DEFAULT_RULE_ICON_BLEND_MODE,
    RULE_ICON_BLEND_MODES,
    RULE_ICON_COLOR_PRESETS,
  } from "../constants/rule-icon"
  import { buildRuleIcon, isLightHex } from "../lib/rule-icon"
  import RuleIcon from "./rule-icon.svelte"

  interface Props {
    value: IconDTO | null
    onChange: (value: IconDTO | null) => void
  }

  let { value, onChange }: Props = $props()

  const MAX_RESULTS = 48

  let popupEl = $state<HTMLDivElement | null>(null)
  let activeCollection = $state<IconDTOCollectionEnum>("logos")
  let selectedColor = $state<string | null>(null)
  let selectedBlendMode = $state<IconDTOBlendEnum>(DEFAULT_RULE_ICON_BLEND_MODE)
  const isCustomColor = $derived(
    selectedColor !== null &&
      !RULE_ICON_COLOR_PRESETS.some((preset) => preset.value === selectedColor),
  )
  let query = $state("")
  let indexes = $state<Partial<Record<IconDTOCollectionEnum, string[]>>>({})
  let loading = $state<Partial<Record<IconDTOCollectionEnum, boolean>>>({})
  let loadErrors = $state<Partial<Record<IconDTOCollectionEnum, string>>>({})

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

  const handleToggle = (event: ToggleEvent) => {
    if (event.newState === "open") {
      const initialCollection: IconDTOCollectionEnum = value?.collection ?? "logos"
      activeCollection = initialCollection
      selectedColor = value?.color ?? null
      selectedBlendMode = value?.blend ?? DEFAULT_RULE_ICON_BLEND_MODE
      void loadIndex(initialCollection)
    } else {
      query = ""
    }
  }

  const setActiveCollection = (next: string) => {
    const collection: IconDTOCollectionEnum = next === "hugeicons" ? "hugeicons" : "logos"
    activeCollection = collection
    void loadIndex(collection)
  }

  const setColor = (color: string | null) => {
    const normalized = color?.toLowerCase() ?? null
    selectedColor = normalized
    if (value) {
      onChange(buildRuleIcon(value.collection, value.name, normalized, selectedBlendMode))
    }
  }

  const setBlendMode = (mode: IconDTOBlendEnum) => {
    selectedBlendMode = mode
    if (value && selectedColor) {
      onChange(buildRuleIcon(value.collection, value.name, selectedColor, mode))
    }
  }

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
    activeCollection === "logos"
      ? "Search logos (chrome, steam...)"
      : "Search icons (home, shield...)",
  )

  const selectIcon = (collection: IconDTOCollectionEnum, name: string) => {
    onChange(buildRuleIcon(collection, name, selectedColor, selectedBlendMode))
    query = ""
    popupEl?.hidePopover()
  }

  const clearIcon = () => {
    selectedColor = null
    selectedBlendMode = DEFAULT_RULE_ICON_BLEND_MODE
    onChange(null)
    popupEl?.hidePopover()
  }
</script>

{#snippet results(collection: IconDTOCollectionEnum)}
  {#if loading[collection]}
    <div class="status" role="status">
      <Spinner size="sm" />
      Loading icons…
    </div>
  {:else if loadErrors[collection]}
    <p class="error" role="alert">{loadErrors[collection]}</p>
  {:else if filtered.length === 0}
    <p class="empty">No matching icons.</p>
  {:else}
    <div class="grid" role="listbox" aria-label={collection === "logos" ? "Logo icons" : "Icons"}>
      {#each filtered as name (name)}
        <button
          type="button"
          role="option"
          class="option"
          aria-selected={value?.collection === collection && value.name === name}
          aria-label={name}
          onclick={() => selectIcon(collection, name)}
        >
          <RuleIcon icon={buildRuleIcon(collection, name, selectedColor, selectedBlendMode)} />
          <span class="name">{name}</span>
        </button>
      {/each}
    </div>
  {/if}
{/snippet}

<div class="root">
  <Popover.Root>
    <Popover.Trigger>
      {#snippet render(props)}
        <Button {...props} variant="outline" size="sm">
          {#if value}
            <RuleIcon icon={value} size="sm" />
            <span class="label">{value.name}</span>
          {:else}
            <IconImage aria-hidden="true" />
            <span class="label">Pick icon</span>
          {/if}
        </Button>
      {/snippet}
    </Popover.Trigger>

    <Popover.Popup side="bottom" align="start" ontoggle={handleToggle}>
      {#snippet render(popupProps)}
        <div {...popupProps} bind:this={popupEl}>
          <div class="content">
            <Tabs.Root bind:value={() => activeCollection, setActiveCollection}>
              <Tabs.List aria-label="Icon collection">
                <Tabs.Tab value="logos">Logos</Tabs.Tab>
                <Tabs.Tab value="hugeicons">Icons</Tabs.Tab>
              </Tabs.List>

              <div class="toolbar">
                <Input
                  type="search"
                  placeholder={searchPlaceholder}
                  bind:value={query}
                  aria-label="Search icons"
                />
                {#if value}
                  <Button variant="ghost" size="sm" onclick={clearIcon}>
                    <IconCancel aria-hidden="true" />
                    Clear
                  </Button>
                {/if}
              </div>

              <div class="colors" role="group" aria-label="Icon color">
                <button
                  type="button"
                  class="swatch"
                  data-default=""
                  aria-pressed={selectedColor === null}
                  aria-label="Default color"
                  onclick={() => setColor(null)}
                >
                  <IconCancel class="icon" aria-hidden="true" />
                </button>
                {#each RULE_ICON_COLOR_PRESETS as preset (preset.value)}
                  <button
                    type="button"
                    class="swatch"
                    style={`--swatch: ${preset.value}`}
                    data-contrast={isLightHex(preset.value) ? "dark" : "light"}
                    aria-pressed={selectedColor === preset.value}
                    aria-label={preset.label}
                    onclick={() => setColor(preset.value)}
                  >
                    {#if selectedColor === preset.value}
                      <IconCheck class="icon" aria-hidden="true" />
                    {/if}
                  </button>
                {/each}
                <Popover.Root>
                  <Popover.Trigger>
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
                  <Popover.Popup side="bottom" align="end">
                    <div class="picker">
                      <ColorPicker.Root
                        value={selectedColor ?? "#34d59a"}
                        onValueChange={(next) => setColor(next)}
                      >
                        <ColorPicker.Area />
                        <ColorPicker.Hue />
                        <ColorPicker.Input />
                      </ColorPicker.Root>

                      {#if activeCollection === "logos"}
                        <div class="blend" role="group" aria-label="Blend mode">
                          <span class="caption">Blend</span>
                          <div class="modes">
                            {#each RULE_ICON_BLEND_MODES as option (option.value)}
                              <button
                                type="button"
                                class="mode"
                                aria-pressed={selectedBlendMode === option.value}
                                onclick={() => setBlendMode(option.value)}
                              >
                                {option.label}
                              </button>
                            {/each}
                          </div>
                        </div>
                      {/if}
                    </div>
                  </Popover.Popup>
                </Popover.Root>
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
          </div>
        </div>
      {/snippet}
    </Popover.Popup>
  </Popover.Root>
  {#if value}
    <IconButton variant="ghost" size="sm" aria-label="Clear icon" onclick={clearIcon}>
      <IconCancel aria-hidden="true" />
    </IconButton>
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
  }

  .label {
    max-inline-size: 10rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .content {
    display: flex;
    flex-direction: column;
    inline-size: min(19.5rem, calc(100dvw - 3rem));
    max-inline-size: 100%;

    :global(.nds-tabs) {
      gap: var(--spacing-sm);
    }

    :global(.nds-tabs-list) {
      display: flex;
    }

    :global(.nds-tabs-tab) {
      flex: 1;
      justify-content: center;
    }
  }

  .toolbar {
    display: flex;
    gap: var(--spacing-xs);
    align-items: center;
    min-inline-size: 0;

    :global(.nds-button) {
      flex-shrink: 0;
      width: auto;
    }
  }

  .colors {
    display: flex;
    gap: var(--spacing-xs);
    align-items: center;
    min-inline-size: 0;
  }

  .swatch {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    inline-size: 1.5rem;
    block-size: 1.5rem;
    padding: 0;
    color: var(--foreground);
    cursor: pointer;
    background-color: var(--swatch, transparent);
    border: 0;
    border-radius: var(--rounded-full);
    transition: scale var(--transition-fast);

    &[data-contrast="dark"] {
      color: var(--background);
    }

    &[data-default] {
      color: var(--muted-foreground);
      background-color: var(--hover-subtle);

      &[aria-pressed="true"] {
        color: var(--foreground);
        background-color: var(--active-item);
      }
    }

    &:hover {
      scale: 1.08;
    }

    &:focus-visible {
      outline: 2px solid var(--foreground);
      outline-offset: 2px;
    }

    :global(.icon) {
      font-size: var(--icon-sm);
    }
  }

  .wheel {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    inline-size: 1.5rem;
    block-size: 1.5rem;
    padding: 0;
    margin-inline-start: auto;
    cursor: pointer;
    background: var(--color-picker-wheel-gradient);
    border: 0;
    border-radius: var(--rounded-full);
    transition: scale var(--transition-fast);

    &:hover {
      scale: 1.08;
    }

    &:focus-visible {
      outline: 2px solid var(--foreground);
      outline-offset: 2px;
    }
  }

  .dot {
    inline-size: 0.75rem;
    block-size: 0.75rem;
    background-color: var(--swatch);
    border-radius: var(--rounded-full);
  }

  .picker {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-sm);
    inline-size: 14rem;
  }

  .blend {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .caption {
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
  }

  .modes {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: var(--spacing-xs);
  }

  .mode {
    min-block-size: 1.625rem;
    padding-inline: var(--spacing-xs);
    font: inherit;
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
    white-space: nowrap;
    cursor: pointer;
    background-color: var(--background);
    border: 0;
    border-radius: var(--rounded-md);
    transition:
      color var(--transition-fast),
      background-color var(--transition-fast);

    &:hover {
      color: var(--foreground);
      background-color: var(--hover-subtle);
    }

    &[aria-pressed="true"] {
      color: var(--foreground);
      background-color: var(--active-item);
    }

    &:focus-visible {
      outline: 2px solid var(--foreground);
      outline-offset: 1px;
    }
  }

  .status {
    display: flex;
    gap: var(--spacing-xs);
    align-items: center;
    padding: var(--spacing-md);
    font-size: var(--control-font);
    color: var(--muted-foreground);
  }

  .error {
    padding: var(--spacing-sm);
    font-size: var(--control-font);
    color: var(--danger);
  }

  .empty {
    padding: var(--spacing-md);
    font-size: var(--control-font);
    color: var(--muted-foreground);
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: var(--spacing-xs);
    max-block-size: 15rem;
    overflow-y: auto;
  }

  .option {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    align-items: center;
    justify-content: center;
    min-block-size: 3.5rem;
    padding: var(--spacing-xs);
    font-size: var(--typography-sm);
    color: var(--foreground);
    cursor: pointer;
    background: transparent;
    border: 1px solid transparent;
    border-radius: var(--rounded-md);

    &:hover {
      background-color: var(--hover-subtle);
    }

    &[aria-selected="true"] {
      background-color: var(--active-item);
      border-color: var(--brand);
    }

    &:focus-visible {
      outline: 2px solid var(--foreground);
      outline-offset: -2px;
    }
  }

  .name {
    max-inline-size: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    color: var(--muted-foreground);
    white-space: nowrap;
  }
</style>
