<script lang="ts">
  import { AlertDialog, Button } from "../../../src/index"

  interface Props {
    closedby?: "closerequest" | "none"
    onConfirm?: () => void
  }

  let { closedby = "closerequest", onConfirm }: Props = $props()

  const titleId = $props.id()
  const descriptionId = `${titleId}-description`
</script>

<AlertDialog.Root {closedby}>
  <AlertDialog.Trigger data-testid="trigger">
    {#snippet render(props)}
      <Button {...props}>Delete</Button>
    {/snippet}
  </AlertDialog.Trigger>

  <AlertDialog.Popup aria-labelledby={titleId} aria-describedby={descriptionId} data-testid="popup">
    <AlertDialog.Title id={titleId} data-testid="title">Delete workspace?</AlertDialog.Title>
    <AlertDialog.Description id={descriptionId} data-testid="description">
      This action cannot be undone.
    </AlertDialog.Description>
    <div style="display: flex; gap: 8px; justify-content: flex-end;">
      <AlertDialog.Close data-testid="cancel">
        {#snippet render(props)}
          <Button {...props} variant="ghost" autofocus>Cancel</Button>
        {/snippet}
      </AlertDialog.Close>
      <Button variant="danger" data-testid="confirm" onclick={onConfirm}>Confirm</Button>
    </div>
  </AlertDialog.Popup>
</AlertDialog.Root>
