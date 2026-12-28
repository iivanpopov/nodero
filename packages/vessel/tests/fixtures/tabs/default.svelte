<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Tabs } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    value?: string
    disableSecond?: boolean
    attachments?: AttachmentLog
  }

  let { value = $bindable("rules"), disableSecond = false, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<Tabs.Root
  bind:value
  class={apiClass}
  style={SVELTE_API_STYLE}
  --test-api-token="root"
  data-testid="root"
  {@attach attach("root")}
>
  <Tabs.List
    aria-label="Rules sections"
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="list"
    data-testid="list"
    {@attach attach("list")}
  >
    <Tabs.Tab
      value="rules"
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="tab-rules"
      data-testid="tab-rules"
      {@attach attach("tab-rules")}
    >
      Rules
    </Tabs.Tab>
    <Tabs.Tab
      value="variables"
      aria-disabled={disableSecond ? "true" : undefined}
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="tab-variables"
      data-testid="tab-variables"
      {@attach attach("tab-variables")}
    >
      Variables
    </Tabs.Tab>
  </Tabs.List>

  <Tabs.Panel
    value="rules"
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="panel-rules"
    data-testid="panel-rules"
    {@attach attach("panel-rules")}
  >
    Rules body
  </Tabs.Panel>
  <Tabs.Panel
    value="variables"
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="panel-variables"
    data-testid="panel-variables"
    {@attach attach("panel-variables")}
  >
    Variables body
  </Tabs.Panel>
</Tabs.Root>
