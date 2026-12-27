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
    attachments?: AttachmentLog
  }

  let { attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<div style="display: grid; place-items: center; min-height: 100dvh; padding: 24px;">
  <Combobox.Root value="alpha">
    <Combobox.Trigger
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="trigger"
      data-testid="trigger"
      {@attach attach("trigger")}
    >
      <Combobox.Value
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="value"
        data-testid="value"
        {@attach attach("value")}
      />
      <span data-slot="combobox-chevron" data-testid="chevron" aria-hidden="true">v</span>
    </Combobox.Trigger>

    <Combobox.Popup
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
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="item"
            data-testid="item-alpha"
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
</div>
