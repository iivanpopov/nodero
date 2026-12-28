<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { ColorPicker } from "../../../src"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  interface Props {
    value?: string
    onValueChange?: (value: string) => void
    attachments?: AttachmentLog
  }

  let { value = $bindable("#34d59a"), onValueChange, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<ColorPicker.Root
  bind:value
  {onValueChange}
  data-testid="root"
  class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
  style={SVELTE_API_STYLE}
  --test-api-token="root"
  {@attach attach("root")}
>
  <ColorPicker.Area
    data-testid="area"
    class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
    style={SVELTE_API_STYLE}
    --test-api-token="area"
    {@attach attach("area")}
  />
  <ColorPicker.Hue
    data-testid="hue"
    class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
    style={SVELTE_API_STYLE}
    --test-api-token="hue"
    {@attach attach("hue")}
  />
  <ColorPicker.Input
    data-testid="input"
    class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
    style={SVELTE_API_STYLE}
    --test-api-token="input"
    {@attach attach("input")}
  />
  <ColorPicker.Swatch
    value="#f26569"
    data-testid="swatch-red"
    class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
    style={SVELTE_API_STYLE}
    --test-api-token="swatch-red"
    {@attach attach("swatch-red")}
  >
    Red
  </ColorPicker.Swatch>
</ColorPicker.Root>
