<script lang="ts">
  import { Checkbox as VesselCheckbox } from "@iivanpopov/vessel"

  import type { CheckboxProps } from "./types"

  let { checked = $bindable(false), class: className, ...external }: CheckboxProps = $props()
</script>

<VesselCheckbox {...external} class={["nds-checkbox", className]} bind:checked />

<style>
  @layer nds {
    :global {
      .nds-checkbox {
        --checkbox-check: url("data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='%23ededed' stroke-width='3' stroke-linecap='round' stroke-linejoin='round'><polyline points='20 6 9 17 4 12'/></svg>");
        --checkbox-dash: url("data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='%23ededed' stroke-width='3.5' stroke-linecap='round' stroke-linejoin='round'><line x1='5' y1='12' x2='19' y2='12'/></svg>");

        position: relative;
        display: inline-grid;
        flex-shrink: 0;
        place-content: center;
        inline-size: 16px;
        aspect-ratio: 1;
        margin: 0;
        appearance: none;
        cursor: pointer;
        background-color: var(--background);
        border: 1px solid var(--border-strong);
        border-radius: var(--radius-sm);
        transition:
          background-color var(--transition-fast) ease,
          border-color var(--transition-fast) ease;

        &::after {
          position: absolute;
          inset: -10px;
          content: "";
        }

        &::before {
          inline-size: 11px;
          aspect-ratio: 1;
          content: "";
          background-color: var(--foreground);
          mask: var(--checkbox-icon) no-repeat center / contain;
          scale: 0;
          transition: scale var(--transition-fast) ease;
        }

        &:checked {
          --checkbox-icon: var(--checkbox-check);

          background-color: var(--brand-surface);
          border-color: var(--brand-border);
        }

        &:indeterminate {
          --checkbox-icon: var(--checkbox-dash);

          background-color: var(--brand-surface);
          border-color: var(--brand-border);
        }

        &:is(:checked, :indeterminate)::before {
          scale: 1;
        }

        &:hover:not(:checked, :indeterminate, :disabled, [aria-disabled="true"]) {
          background-color: var(--hover);
          border-color: var(--foreground);
        }

        &:focus-visible {
          outline: 2px solid transparent;
          box-shadow: var(--focus-ring);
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
        .nds-checkbox,
        .nds-checkbox::before {
          transition: none;
        }
      }
    }
  }
</style>
