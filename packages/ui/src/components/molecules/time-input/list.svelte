<script lang="ts">
  import { TimeInput as VesselTimeInput } from "@iivanpopov/vessel"

  import type { TimeInputListProps } from "./types"

  let { part, render, children, class: className, ...external }: TimeInputListProps = $props()
</script>

{#if render}
  <VesselTimeInput.List {part} {...external} {render} class={["nds-time-input-list", className]} />
{:else}
  <div class="nds-time-input-column">
    <span class="nds-time-input-heading" aria-hidden="true">
      {part === "hour" ? "HH" : "MM"}
    </span>
    <VesselTimeInput.List {part} {...external} class={["nds-time-input-list", className]}>
      {@render children?.()}
    </VesselTimeInput.List>
  </div>
{/if}

<style>
  @layer nds {
    :global {
      .nds-time-input-column {
        display: flex;
        flex-direction: column;
        inline-size: 3.75rem;
        min-inline-size: 0;
        min-block-size: 0;

        &:first-child {
          border-inline-end: 1px solid var(--border);
        }
      }

      .nds-time-input-heading {
        padding-block: 6px;
        font-size: var(--typography-xs);
        font-weight: 500;
        color: var(--muted-foreground);
        text-align: center;
        letter-spacing: 0.05em;
        border-block-end: 1px solid var(--border);
      }

      .nds-time-input-list {
        display: flex;
        flex: 1;
        flex-direction: column;
        gap: 2px;
        min-block-size: 0;
        max-block-size: 13.5rem;
        padding: 6px;
        overflow: hidden auto;
        overscroll-behavior: contain;

        @supports not selector(::-webkit-scrollbar) {
          scrollbar-width: none;
        }

        &::-webkit-scrollbar {
          inline-size: 4px;
        }

        &::-webkit-scrollbar-button {
          display: none;
          inline-size: 0;
          block-size: 0;
        }

        &::-webkit-scrollbar-track {
          background: transparent;
        }

        &::-webkit-scrollbar-thumb {
          background-color: transparent;
          border-radius: var(--radius-full);
        }

        &:hover::-webkit-scrollbar-thumb {
          background-color: var(--border-strong);
        }
      }
    }
  }
</style>
