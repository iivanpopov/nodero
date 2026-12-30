<script lang="ts">
  import { AlertDialog, Tooltip } from "../../../src/index"

  let visible = $state(true)
</script>

<Tooltip.Root hideDelay={120}>
  <div style="display: flex; gap: 24px; padding: 64px;">
    {#if visible}
      <AlertDialog.Root id="delete-dialog">
        <Tooltip.Trigger content="Revoke API key">
          {#snippet render(tooltipProps)}
            <AlertDialog.Trigger {...tooltipProps} data-testid="trigger">
              Revoke
            </AlertDialog.Trigger>
          {/snippet}
        </Tooltip.Trigger>
        <AlertDialog.Popup data-testid="dialog">
          <AlertDialog.Close data-testid="cancel">Cancel</AlertDialog.Close>
          <button
            type="button"
            data-testid="confirm"
            onclick={(event) => {
              event.currentTarget.closest("dialog")?.close()
              visible = false
            }}
          >
            Confirm
          </button>
        </AlertDialog.Popup>
      </AlertDialog.Root>
    {/if}
  </div>
  <Tooltip.Popup data-testid="hint" />
</Tooltip.Root>
