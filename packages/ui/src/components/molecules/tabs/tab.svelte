<script lang="ts">
  import { Tabs } from "@iivanpopov/vessel"

  let { class: className, ...external }: Tabs.TabsTabProps = $props()
</script>

<Tabs.Tab {...external} class={["nds-tabs-tab", className]} />

<style>
  @layer nds {
    :global {
      .nds-tabs-tab {
        display: inline-flex;
        align-items: center;
        min-block-size: calc(var(--control-sm) - 4px);
        padding: 0 var(--spacing-md);
        font-size: var(--typography-sm);
        color: var(--muted-foreground);
        white-space: nowrap;
        cursor: pointer;
        background: transparent;
        border: 0;
        border-radius: var(--radius-sm);
        transition:
          color var(--transition-fast) ease,
          background-color var(--transition-fast) ease;

        &:hover:not([aria-disabled="true"]) {
          color: var(--foreground);
        }

        &[aria-selected="true"] {
          color: var(--foreground);
          background-color: var(--surface);
        }

        &:focus-visible {
          outline: 2px solid transparent;
          box-shadow: var(--focus-ring);
        }

        &[aria-disabled="true"] {
          cursor: auto;
          opacity: 0.5;
        }
      }

      @media (prefers-reduced-motion: reduce) {
        .nds-tabs-tab {
          transition: none;
        }
      }
    }
  }
</style>
