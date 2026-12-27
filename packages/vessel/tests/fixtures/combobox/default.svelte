<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Combobox } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    value?: string
    open?: boolean
    onValueChange?: (value: string) => void
    onSelectItem?: (value: string) => void
    attachments?: AttachmentLog
  }

  let {
    value = $bindable("alpha"),
    open = $bindable(false),
    onValueChange,
    onSelectItem,
    attachments,
  }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<div style="display: grid; place-items: center; min-height: 100dvh; padding: 24px;">
  <Combobox.Root bind:value bind:open {onValueChange}>
    <Combobox.Trigger
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="trigger"
      data-testid="trigger"
      {@attach attach("trigger")}
    >
      <Combobox.Value
        placeholder="Select workspace"
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="value"
        data-testid="value"
        {@attach attach("value")}
      />
    </Combobox.Trigger>

    <Combobox.Popup
      side="bottom"
      align="start"
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="popup"
      data-testid="popup"
      {@attach attach("popup")}
    >
      <div style="display: flex; gap: 4px; align-items: center;">
        <Combobox.Input
          placeholder="Find workspace..."
          class={apiClass}
          style={SVELTE_API_STYLE}
          --test-api-token="input"
          data-testid="input"
          {@attach attach("input")}
        />
        <Combobox.Clear
          class={apiClass}
          style={SVELTE_API_STYLE}
          --test-api-token="clear"
          data-testid="clear"
          {@attach attach("clear")}
        >
          x
        </Combobox.Clear>
      </div>
      <Combobox.List
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="list"
        data-testid="list"
        {@attach attach("list")}
      >
        <Combobox.Empty
          class={apiClass}
          style={SVELTE_API_STYLE}
          --test-api-token="empty"
          data-testid="empty"
          {@attach attach("empty")}
        >
          No workspaces found.
        </Combobox.Empty>
        <Combobox.Group
          class={apiClass}
          style={SVELTE_API_STYLE}
          --test-api-token="group"
          data-testid="group"
          {@attach attach("group")}
        >
          <Combobox.GroupLabel
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="group-label"
            data-testid="group-label"
            {@attach attach("group-label")}
          >
            Workspaces
          </Combobox.GroupLabel>
          <Combobox.Item
            value="alpha"
            label="Alpha Team"
            keywords={["primary"]}
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="item"
            data-testid="item-alpha"
            onSelect={onSelectItem}
            {@attach attach("item")}
          >
            <span>Alpha Team</span>
            <Combobox.ItemIndicator
              class={apiClass}
              style={SVELTE_API_STYLE}
              --test-api-token="item-indicator"
              data-testid="check-alpha"
              {@attach attach("item-indicator")}
            >
              ✓
            </Combobox.ItemIndicator>
          </Combobox.Item>
          <Combobox.Item
            value="beta"
            label="Beta Labs"
            keywords={["staging"]}
            data-testid="item-beta"
            onSelect={onSelectItem}
          >
            <span>Beta Labs</span>
            <Combobox.ItemIndicator data-testid="check-beta">✓</Combobox.ItemIndicator>
          </Combobox.Item>
          <Combobox.Item
            value="gamma"
            label="Gamma Corp"
            aria-disabled="true"
            data-testid="item-gamma"
            onSelect={onSelectItem}
          >
            <span>Gamma Corp</span>
            <Combobox.ItemIndicator data-testid="check-gamma">✓</Combobox.ItemIndicator>
          </Combobox.Item>
        </Combobox.Group>
      </Combobox.List>
      <Combobox.Separator
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="separator"
        data-testid="separator"
        {@attach attach("separator")}
      />
    </Combobox.Popup>
  </Combobox.Root>

  <button type="button" data-testid="external-toggle" onclick={() => (open = !open)}>
    Toggle
  </button>
</div>
