<script lang="ts">
  import { Dialog } from "../../../src/index"

  interface Props {
    onClose?: (returnValue: string) => void
  }

  let { onClose }: Props = $props()

  const titleId = $props.id()
</script>

<Dialog.Root>
  <Dialog.Trigger data-testid="trigger">Open dialog</Dialog.Trigger>
  <Dialog.Popup
    aria-labelledby={titleId}
    data-testid="popup"
    onclose={(event) => onClose?.((event.currentTarget as HTMLDialogElement).returnValue)}
  >
    <Dialog.Title id={titleId} data-testid="title">Confirm action</Dialog.Title>
    <form method="dialog">
      <button type="submit" value="confirmed" data-testid="form-submit">Confirm</button>
    </form>
  </Dialog.Popup>
</Dialog.Root>
