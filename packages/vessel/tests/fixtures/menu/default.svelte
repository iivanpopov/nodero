<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Menu } from "../../../src/index"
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
      u***@example.com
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
      <Menu.Label
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="label"
        data-testid="label"
        {@attach attach("label")}
      >
        Signed in as
      </Menu.Label>
      <Menu.Separator
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="separator"
        data-testid="separator"
        {@attach attach("separator")}
      />
      <Menu.Item
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="item"
        data-testid="settings"
        {@attach attach("item")}
      >
        Settings
      </Menu.Item>
      <Menu.Item disabled data-testid="disabled">Billing</Menu.Item>
      <Menu.Item data-testid="logout" onclick={onLogout}>Log out</Menu.Item>
    </Menu.Popup>
  </Menu.Root>
</div>
