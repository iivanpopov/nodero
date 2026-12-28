<script lang="ts">
  import { Switch as VesselSwitch } from "@iivanpopov/vessel"

  import type { SwitchProps } from "./types"

  let {
    checked = $bindable(false),
    size = "md",
    class: className,
    ...external
  }: SwitchProps = $props()
</script>

<VesselSwitch {...external} data-size={size} class={["nds-switch", className]} bind:checked />

<style>
  @layer nds {
    :global {
      .nds-switch {
        position: relative;
        flex-shrink: 0;
        width: 40px;
        height: 24px;
        appearance: none;
        cursor: pointer;
        background-color: var(--background);
        border: 1px solid var(--border-highlight);
        border-radius: var(--rounded-full);
        transition:
          background-color var(--transition-fast) ease,
          border-color var(--transition-fast) ease;

        &::before {
          position: absolute;
          inset-block-start: 3px;
          inset-inline-start: 3px;
          width: 16px;
          height: 16px;
          content: "";
          background-color: var(--muted-foreground);
          border-radius: var(--rounded-full);
          transition:
            translate var(--transition-fast) ease,
            background-color var(--transition-fast) ease;
        }

        &:checked {
          background-color: var(--brand);
          border-color: var(--brand);

          &::before {
            background-color: var(--background);
            translate: 16px 0;
          }

          &:dir(rtl)::before {
            translate: -16px 0;
          }
        }

        &:hover:not(:disabled, [aria-disabled="true"]) {
          background-color: color-mix(in oklab, var(--foreground) 6%, var(--background));

          &::before {
            background-color: var(--foreground);
          }
        }

        &:checked:hover:not(:disabled, [aria-disabled="true"]) {
          --switch-checked-hover: color-mix(in oklab, var(--brand) 88%, var(--foreground));

          background-color: var(--switch-checked-hover);
          border-color: var(--switch-checked-hover);

          &::before {
            background-color: var(--background);
          }
        }

        &:focus-visible {
          outline: 2px solid transparent;
          border-color: var(--foreground);
        }

        &[data-size="sm"] {
          width: 32px;
          height: 18px;

          &::before {
            inset-block-start: 2px;
            inset-inline-start: 2px;
            width: 12px;
            height: 12px;
          }

          &:checked::before {
            translate: 14px 0;
          }

          &:checked:dir(rtl)::before {
            translate: -14px 0;
          }
        }

        &:disabled {
          pointer-events: none;
          opacity: 0.5;
        }

        &[aria-disabled="true"] {
          cursor: auto;
          opacity: 0.5;
        }
      }

      @media (prefers-reduced-motion: reduce) {
        .nds-switch,
        .nds-switch::before {
          transition: none;
        }
      }
    }
  }
</style>
