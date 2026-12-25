<script lang="ts">
  import { Dialog } from "../../../src/index"

  interface Props {
    onClose?: (returnValue: string) => void
  }

  let { onClose }: Props = $props()
</script>

<Dialog.Root>
  <Dialog.Trigger data-testid="trigger">Open dialog</Dialog.Trigger>
  <Dialog.Popup
    data-testid="popup"
    onclose={(event) => onClose?.((event.currentTarget as HTMLDialogElement).returnValue)}
  >
    <Dialog.Title data-testid="title">Confirm action</Dialog.Title>
    <form method="dialog">
      <button type="submit" value="confirmed" data-testid="form-submit">Confirm</button>
    </form>
  </Dialog.Popup>
</Dialog.Root>
