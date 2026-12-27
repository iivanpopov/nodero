<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Table } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    label?: string
    attachments?: AttachmentLog
  }

  let { label, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<Table.Root
  {label}
  class={apiClass}
  style={SVELTE_API_STYLE}
  --test-api-token="root"
  data-testid="root"
  {@attach attach("root")}
>
  <Table.Content
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="content"
    data-testid="content"
    {@attach attach("content")}
  >
    <Table.Caption
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="caption"
      data-testid="caption"
      {@attach attach("caption")}
    >
      Keys
    </Table.Caption>
    <Table.Header
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="header"
      data-testid="header"
      {@attach attach("header")}
    >
      <Table.Row
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="row"
        data-testid="row"
        {@attach attach("row")}
      >
        <Table.Head
          align="end"
          class={apiClass}
          style={SVELTE_API_STYLE}
          --test-api-token="head"
          data-testid="head"
          {@attach attach("head")}
        >
          Key
        </Table.Head>
      </Table.Row>
    </Table.Header>
    <Table.Body
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="body"
      data-testid="body"
      {@attach attach("body")}
    >
      <Table.Row>
        <Table.Cell
          align="center"
          class={apiClass}
          style={SVELTE_API_STYLE}
          --test-api-token="cell"
          data-testid="cell"
          {@attach attach("cell")}
        >
          ndr_12345678
        </Table.Cell>
      </Table.Row>
    </Table.Body>
    <Table.Footer
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="footer"
      data-testid="footer"
      {@attach attach("footer")}
    >
      <Table.Row>
        <Table.Cell>1 key</Table.Cell>
      </Table.Row>
    </Table.Footer>
  </Table.Content>
</Table.Root>
