<script lang="ts">
  import { Field as VesselField } from "@iivanpopov/vessel"

  import type { FieldControlProps } from "./types"
  import { Input } from "../../atoms/input"

  let {
    value = $bindable(""),
    render: externalRender,
    size,
    ...external
  }: FieldControlProps = $props()
</script>

<VesselField.Control {...external}>
  {#snippet render(controlProps)}
    {#if externalRender}
      <Input {...controlProps} {size} render={externalRender} />
    {:else}
      <Input {...controlProps} {size} bind:value />
    {/if}
  {/snippet}
</VesselField.Control>
