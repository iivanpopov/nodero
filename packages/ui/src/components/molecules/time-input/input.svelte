<script lang="ts">
  import { TimeInput as VesselTimeInput } from "@iivanpopov/vessel"

  import type { TimeInputInputProps } from "./types"
  import * as InputGroup from "../input-group"

  let { render, children: _, class: className, ...external }: TimeInputInputProps = $props()
</script>

{#if render}
  <VesselTimeInput.Input {...external} {render} class={["nds-time-input-control", className]} />
{:else}
  <VesselTimeInput.Input {...external} class={["nds-time-input-control", className]}>
    {#snippet render(inputProps)}
      <InputGroup.Control {...inputProps}>
        {#snippet render(controlProps)}
          <input {...controlProps} value={inputProps.value} />
        {/snippet}
      </InputGroup.Control>
    {/snippet}
  </VesselTimeInput.Input>
{/if}

<style>
  @layer nds {
    :global {
      .nds-time-input-control {
        font-variant-numeric: tabular-nums;
      }
    }
  }
</style>
