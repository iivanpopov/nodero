<script lang="ts">
  import type { TimeInputGroupProps } from "./types"
  import * as InputGroup from "../input-group"

  let { class: className, ...external }: TimeInputGroupProps = $props()
</script>

<InputGroup.Root {...external} class={["nds-time-input-group", className]} />

<style>
  @layer nds {
    :global {
      .nds-input-group.nds-time-input-group {
        gap: var(--spacing-xs);
        padding-inline-start: var(--spacing-sm);
      }
    }
  }
</style>
