<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Button, Menu } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    side?: Menu.Side
    align?: Menu.Align
    onLogout?: () => void
    attachments?: AttachmentLog
  }

  let { side = "bottom", align = "end", onLogout, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<div style="display: grid; place-items: center; min-height: 100dvh; padding: 24px;">
  <Menu.Root>
    <Menu.Trigger
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="trigger"
      data-testid="trigger"
      {@attach attach("trigger")}
    >
      {#snippet render(props)}
        <Button {...props}>u***@example.com</Button>
      {/snippet}
    </Menu.Trigger>

    <Menu.Popup
      {side}
      {align}
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="popup"
      data-testid="popup"
      {@attach attach("popup")}
    >
      {#snippet render(popupProps)}
        <section {...popupProps}>
          <Menu.Label
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="label"
            data-testid="label"
            {@attach attach("label")}
          >
            {#snippet render(labelProps)}
              <p {...labelProps}>Signed in as</p>
            {/snippet}
          </Menu.Label>
          <Menu.Separator
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="separator"
            data-testid="separator"
            {@attach attach("separator")}
          >
            {#snippet render(sepProps)}
              <div {...sepProps}></div>
            {/snippet}
          </Menu.Separator>
          <Menu.Item
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="item"
            data-testid="settings"
            {@attach attach("item")}
          >
            {#snippet render(itemProps)}
              <a {...itemProps} href="#settings">Settings</a>
            {/snippet}
          </Menu.Item>
          <Menu.Item disabled data-testid="disabled">
            {#snippet render(itemProps)}
              <button {...itemProps}>Billing</button>
            {/snippet}
          </Menu.Item>
          <Menu.Item data-testid="logout" onclick={onLogout}>
            {#snippet render(itemProps)}
              <button {...itemProps}>Log out</button>
            {/snippet}
          </Menu.Item>
        </section>
      {/snippet}
    </Menu.Popup>
  </Menu.Root>
</div>
