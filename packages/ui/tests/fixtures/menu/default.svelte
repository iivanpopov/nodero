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
    attachments?: AttachmentLog
  }

  let { attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<div style="display: grid; place-items: center; min-height: 100dvh; padding: 24px;">
  <Menu.Root>
    <Menu.Trigger>
      {#snippet render(props)}
        <Button {...props} variant="ghost" data-testid="trigger">Actions</Button>
      {/snippet}
    </Menu.Trigger>

    <Menu.Popup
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
        --test-api-token="settings"
        data-testid="settings"
        {@attach attach("settings")}
      >
        Settings
      </Menu.Item>
      <Menu.Item variant="danger" data-testid="logout">Log out</Menu.Item>
    </Menu.Popup>
  </Menu.Root>
</div>
