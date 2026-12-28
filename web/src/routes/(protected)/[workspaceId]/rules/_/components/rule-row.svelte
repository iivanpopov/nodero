<script lang="ts">
  import { Switch } from "@nodero/ui"

  import IconCancel from "~icons/hugeicons/cancel-01"
  import IconCheck from "~icons/hugeicons/tick-02"

  import type { RuleDTO } from "#api"

  import RuleIcon from "./rule-icon.svelte"

  interface Props {
    rule: RuleDTO
    isHighlighted: boolean
    isDimmed: boolean
    isParentDisabled?: boolean
    isPending: boolean
    onEditRule: (rule: RuleDTO) => void
    onToggleEnabled: (rule: RuleDTO, input: HTMLInputElement) => void
  }

  let {
    rule,
    isHighlighted,
    isDimmed,
    isParentDisabled = false,
    isPending,
    onEditRule,
    onToggleEnabled,
  }: Props = $props()
</script>

<li
  class="root"
  data-highlighted={isHighlighted ? "" : undefined}
  data-dimmed={isDimmed ? "" : undefined}
>
  <button type="button" class="option" onclick={() => onEditRule(rule)}>
    <span
      class="action"
      data-action={rule.action}
      role="img"
      aria-label={rule.action === "deny" ? "Deny rule" : "Allow rule"}
    >
      {#if rule.action === "deny"}
        <IconCancel aria-hidden="true" />
      {:else}
        <IconCheck aria-hidden="true" />
      {/if}
    </span>
    {#if rule.icon}
      <RuleIcon icon={rule.icon} size="sm" />
    {/if}
    <span class="name" data-disabled={isParentDisabled || !rule.enabled ? "" : undefined}>
      {rule.name}
    </span>
  </button>

  <Switch
    size="sm"
    checked={rule.enabled}
    aria-disabled={isPending}
    aria-busy={isPending}
    aria-label={`Toggle ${rule.name}`}
    onchange={(e) => onToggleEnabled(rule, e.currentTarget)}
  />
</li>

<style>
  .root {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    justify-content: space-between;
    min-block-size: var(--control-md);
    padding-inline: var(--spacing-sm);
    border-radius: var(--rounded-md);
    transition:
      background-color var(--transition-fast) ease,
      opacity var(--transition-fast) ease;

    &:hover {
      background-color: var(--hover-subtle);
    }

    &[data-dimmed] {
      opacity: 0.35;

      &:hover {
        opacity: 0.8;
      }
    }
  }

  .action {
    display: inline-flex;
    flex-shrink: 0;
    font-size: var(--icon-sm);

    &[data-action="deny"] {
      color: var(--danger);
    }

    &[data-action="allow"] {
      color: var(--brand);
    }
  }

  .option {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    gap: var(--spacing-sm);
    align-items: center;
    min-inline-size: 0;
    padding: var(--spacing-xs) var(--spacing-sm);
    color: var(--foreground);
    text-align: start;
    cursor: pointer;
    user-select: none;
    background: transparent;
    border: 0;
    border-radius: var(--rounded-md);
  }

  .name {
    font-size: var(--control-font);

    &[data-disabled] {
      color: var(--muted-foreground);
      text-decoration: line-through;
    }
  }
</style>
