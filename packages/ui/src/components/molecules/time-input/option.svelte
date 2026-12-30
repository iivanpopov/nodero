<script lang="ts">
  import { TimeInput as VesselTimeInput } from "@iivanpopov/vessel"

  import type { TimeInputOptionProps } from "./types"

  let { class: className, ...external }: TimeInputOptionProps = $props()
</script>

<VesselTimeInput.Option {...external} class={["nds-time-input-option", className]} />

<style>
  @layer nds {
    :global {
      .nds-time-input-option {
        display: flex;
        flex-shrink: 0;
        align-items: center;
        justify-content: center;
        min-block-size: var(--control-sm);
        padding-inline: var(--spacing-xs);
        font-size: var(--typography-sm);
        font-variant-numeric: tabular-nums;
        color: var(--muted-foreground);
        background: transparent;
        border: 1px solid transparent;
        border-radius: var(--radius-md);
        transition:
          color var(--transition-fast),
          background-color var(--transition-fast),
          border-color var(--transition-fast);

        &:hover {
          color: var(--foreground);
          background-color: var(--hover);
        }

        &:focus-visible {
          color: var(--foreground);
          outline: 2px solid transparent;
          box-shadow: var(--focus-ring);
        }

        &[aria-selected="true"] {
          font-weight: 500;
          color: var(--brand);
          background-color: var(--brand-tint);
          border-color: var(--brand-border);
        }
      }
    }
  }
</style>
