<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Button, Combobox } from "../../../src/index"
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

  const labelByValue: Record<string, string> = {
    alpha: "Alpha Team",
    beta: "Beta Labs",
    gamma: "Gamma Corp",
  }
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
      {#snippet render(props)}
        <Button {...props}>
          <Combobox.Value
            placeholder="Select workspace"
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="value"
            data-testid="value"
            {@attach attach("value")}
          >
            {#snippet render(valueProps)}
              <span {...valueProps}>{labelByValue[value] ?? "Select workspace"}</span>
            {/snippet}
          </Combobox.Value>
        </Button>
      {/snippet}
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
                    <p {...emptyProps}>
                      {emptyProps.hidden ? "" : "No workspaces found."}
                    </p>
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
                        keywords={["primary"]}
                        class={apiClass}
                        style={SVELTE_API_STYLE}
                        --test-api-token="item"
                        data-testid="item-alpha"
                        onSelect={onSelectItem}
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
                      <Combobox.Item
                        value="beta"
                        label="Beta Labs"
                        keywords={["staging"]}
                        data-testid="item-beta"
                        onSelect={onSelectItem}
                      >
                        {#snippet render(itemProps)}
                          <li {...itemProps}>
                            <span>Beta Labs</span>
                            <Combobox.ItemIndicator data-testid="check-beta">
                              {#snippet render(indicatorProps)}
                                <span {...indicatorProps}>✓</span>
                              {/snippet}
                            </Combobox.ItemIndicator>
                          </li>
                        {/snippet}
                      </Combobox.Item>
                      <Combobox.Item
                        value="gamma"
                        label="Gamma Corp"
                        aria-disabled="true"
                        data-testid="item-gamma"
                        onSelect={onSelectItem}
                      >
                        {#snippet render(itemProps)}
                          <li {...itemProps}>
                            <span>Gamma Corp</span>
                            <Combobox.ItemIndicator data-testid="check-gamma">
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

  <button type="button" data-testid="external-toggle" onclick={() => (open = !open)}>
    Toggle
  </button>
</div>
