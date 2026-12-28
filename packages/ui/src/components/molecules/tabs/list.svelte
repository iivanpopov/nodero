<script lang="ts">
  import { Tabs } from "@iivanpopov/vessel"

  let { class: className, ...external }: Tabs.TabsListProps = $props()
</script>

<Tabs.List {...external} class={["nds-tabs-list", className]} />

<style>
  @layer nds {
    :global {
      .nds-tabs-list {
        display: inline-flex;
        gap: 2px;
        align-items: center;
        padding: 3px;
        background-color: var(--background);
        border: 1px solid var(--border);
        border-radius: var(--rounded-md);
      }
    }
  }
</style>
