<script lang="ts">
  import { Tooltip } from "../../../src/index"

  let visible = $state(true)
</script>

<Tooltip.Root hideDelay={120}>
  <div style="display: flex; gap: 24px; padding: 64px;">
    <Tooltip.Trigger content="Keep item" data-testid="other">Keep</Tooltip.Trigger>
    {#if visible}
      <Tooltip.Trigger
        content="Delete item"
        data-testid="trigger"
        onclick={() => (visible = false)}
      >
        Delete
      </Tooltip.Trigger>
    {/if}
  </div>
  <Tooltip.Popup data-testid="popup" />
</Tooltip.Root>
