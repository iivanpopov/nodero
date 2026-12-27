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
      {#snippet render(props)}
        <button {...props}>
          <Combobox.Value
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="value"
            data-testid="value"
            {@attach attach("value")}
          >
            {#snippet render(valueProps)}
              <span {...valueProps}>Alpha Team</span>
            {/snippet}
          </Combobox.Value>
          <span data-slot="combobox-chevron" data-testid="chevron" aria-hidden="true">v</span>
        </button>
      {/snippet}
    </Combobox.Trigger>

    <Combobox.Popup
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="popup"
      data-testid="popup"
      {@attach attach("popup")}
    >
      {#snippet render(popupProps)}
        <section {...popupProps}>
          <div style="display: flex; gap: 4px; align-items: center;">
            <Combobox.Input
              placeholder="Find workspace..."
              class={apiClass}
              style={SVELTE_API_STYLE}
              --test-api-token="input"
              data-testid="input"
              {@attach attach("input")}
            >
              {#snippet render(inputProps)}
                <input {...inputProps} />
              {/snippet}
            </Combobox.Input>
            <Combobox.Clear
              class={apiClass}
              style={SVELTE_API_STYLE}
              --test-api-token="clear"
              data-testid="clear"
              {@attach attach("clear")}
            >
              {#snippet render(clearProps)}
                <button {...clearProps}>x</button>
              {/snippet}
            </Combobox.Clear>
          </div>
          <Combobox.List
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="list"
            data-testid="list"
            {@attach attach("list")}
          >
            {#snippet render(listProps)}
              <ul {...listProps}>
                <Combobox.Empty
                  class={apiClass}
                  style={SVELTE_API_STYLE}
                  --test-api-token="empty"
                  data-testid="empty"
                  {@attach attach("empty")}
                >
                  {#snippet render(emptyProps)}
                    <p {...emptyProps}>No workspaces found.</p>
                  {/snippet}
                </Combobox.Empty>
                <Combobox.Group
                  class={apiClass}
                  style={SVELTE_API_STYLE}
                  --test-api-token="group"
                  data-testid="group"
                  {@attach attach("group")}
                >
                  {#snippet render(groupProps)}
                    <div {...groupProps}>
                      <Combobox.GroupLabel
                        class={apiClass}
                        style={SVELTE_API_STYLE}
                        --test-api-token="group-label"
                        data-testid="group-label"
                        {@attach attach("group-label")}
                      >
                        {#snippet render(labelProps)}
                          <span {...labelProps}>Workspaces</span>
                        {/snippet}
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
                        {#snippet render(itemProps)}
                          <li {...itemProps}>
                            <span>Alpha Team</span>
                            <Combobox.ItemIndicator
                              class={apiClass}
                              style={SVELTE_API_STYLE}
                              --test-api-token="item-indicator"
                              data-testid="check-alpha"
                              {@attach attach("item-indicator")}
                            >
                              {#snippet render(indicatorProps)}
                                <span {...indicatorProps}>✓</span>
                              {/snippet}
                            </Combobox.ItemIndicator>
                          </li>
                        {/snippet}
                      </Combobox.Item>
                    </div>
                  {/snippet}
                </Combobox.Group>
              </ul>
            {/snippet}
          </Combobox.List>
          <Combobox.Separator
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="separator"
            data-testid="separator"
            {@attach attach("separator")}
          >
            {#snippet render(sepProps)}
              <div {...sepProps}></div>
            {/snippet}
          </Combobox.Separator>
        </section>
      {/snippet}
    </Combobox.Popup>
  </Combobox.Root>
</div>
