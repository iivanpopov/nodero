<script lang="ts">
  import { Dialog } from "../../../src/index"

  interface Props {
    closedby?: Dialog.ClosedBy
    closeCommand?: "close" | "request-close"
    closeValue?: string
    onCancel?: (event: Event) => void
    onClose?: (returnValue: string) => void
  }

  let { closedby, closeCommand = "close", closeValue, onCancel, onClose }: Props = $props()

  const titleId = $props.id()
  const descriptionId = `${titleId}-description`
</script>

<Dialog.Root {closedby}>
  <Dialog.Trigger data-testid="trigger">Open dialog</Dialog.Trigger>
  <Dialog.Popup
    aria-labelledby={titleId}
    aria-describedby={descriptionId}
    data-testid="popup"
    oncancel={(event) => onCancel?.(event)}
    onclose={(event) => onClose?.((event.currentTarget as HTMLDialogElement).returnValue)}
  >
    <Dialog.Title id={titleId} data-testid="title">Dialog title</Dialog.Title>
    <Dialog.Description id={descriptionId} data-testid="description">
      Dialog description
    </Dialog.Description>
    <Dialog.Close command={closeCommand} value={closeValue} data-testid="close">
      Close dialog
    </Dialog.Close>
  </Dialog.Popup>
</Dialog.Root>
