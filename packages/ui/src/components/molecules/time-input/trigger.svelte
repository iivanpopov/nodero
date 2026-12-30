<script lang="ts">
  import { TimeInput as VesselTimeInput } from "@iivanpopov/vessel"

  import IconClock from "~icons/hugeicons/clock-01"

  import type { TimeInputTriggerProps } from "./types"
  import { IconButton } from "../../atoms/icon-button"
  import * as InputGroup from "../input-group"

  let { render, children, class: className, ...external }: TimeInputTriggerProps = $props()
</script>

{#if render}
  <VesselTimeInput.Trigger {...external} {render} class={["nds-time-input-trigger", className]} />
{:else}
  <InputGroup.Addon align="end">
    <VesselTimeInput.Trigger {...external} class={["nds-time-input-trigger", className]}>
      {#snippet render(triggerProps)}
        <IconButton {...triggerProps} variant="ghost" size="sm">
          {#if children}
            {@render children()}
          {:else}
            <IconClock />
          {/if}
        </IconButton>
      {/snippet}
    </VesselTimeInput.Trigger>
  </InputGroup.Addon>
{/if}

<style>
  @layer nds {
    :global {
      .nds-icon-button.nds-time-input-trigger {
        min-inline-size: calc(var(--control-sm) - 2px);
        min-block-size: calc(var(--control-sm) - 2px);
      }
    }
  }
</style>
