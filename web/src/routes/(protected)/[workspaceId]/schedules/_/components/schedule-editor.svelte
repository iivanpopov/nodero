<script lang="ts">
  import { Button, Dialog, IconButton, Spinner, Tooltip } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"

  import IconCancel from "~icons/hugeicons/cancel-01"

  import type { ScheduleDTO } from "#api"
  import {
    postApiV1WorkspacesWorkspaceIdSchedulesMutationOptions,
    putApiV1WorkspacesWorkspaceIdSchedulesIdMutationOptions,
  } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"
  import { invalidatePolicyData } from "#routes/(protected)/[workspaceId]/_/lib/policy-cache.ts"
  import {
    ScheduleDraft,
    ScheduleFields,
  } from "#routes/(protected)/[workspaceId]/_/modules/schedules/index.ts"

  interface Props {
    workspaceId: number
  }

  let { workspaceId }: Props = $props()

  const createScheduleMutation = createMutation(() =>
    postApiV1WorkspacesWorkspaceIdSchedulesMutationOptions(),
  )
  const updateScheduleMutation = createMutation(() =>
    putApiV1WorkspacesWorkspaceIdSchedulesIdMutationOptions(),
  )

  const pending = $derived(createScheduleMutation.isPending || updateScheduleMutation.isPending)

  let dialog: HTMLDialogElement
  let id = $state<number>()
  let draft = $state.raw(new ScheduleDraft())
  let error = $state("")

  const submit = async (event: SubmitEvent) => {
    event.preventDefault()
    if (pending) return
    error = draft.validate()
    if (error) return
    const path = { workspace_id: workspaceId }
    const body = draft.payload()
    const result = await toResult(
      id
        ? updateScheduleMutation.mutateAsync({ path: { ...path, id }, body })
        : createScheduleMutation.mutateAsync({ path, body }),
    )
    if (!result.ok) {
      error = formatApiError(result.error, "Failed to save schedule.")
      return
    }
    dialog.close()
    await invalidatePolicyData(path.workspace_id)
  }

  export const open = (schedule?: ScheduleDTO) => {
    id = schedule?.id
    draft = new ScheduleDraft(schedule)
    error = ""
    dialog.showModal()
  }
</script>

<Dialog.Root>
  <Dialog.Popup aria-label={id ? "Edit schedule" : "Create schedule"}>
    {#snippet render(props)}
      <dialog {...props} class={[props.class, "root"]} bind:this={dialog}>
        <form onsubmit={submit} class="form">
          <div class="header">
            <Dialog.Title>{id ? "Edit schedule" : "Create schedule"}</Dialog.Title>
            <Tooltip.Trigger content="Close">
              {#snippet render(tooltipProps)}
                <IconButton
                  {...tooltipProps}
                  type="button"
                  variant="ghost"
                  size="sm"
                  aria-label="Close"
                  onclick={() => dialog.close()}
                >
                  <IconCancel aria-hidden="true" />
                </IconButton>
              {/snippet}
            </Tooltip.Trigger>
          </div>

          <div class="body">
            <ScheduleFields {draft} standalone />
            {#if error}<p class="error" role="alert">{error}</p>{/if}
          </div>

          <div class="footer">
            <Button type="button" variant="ghost" onclick={() => dialog.close()}>Cancel</Button>
            <Button variant="primary" type="submit" aria-disabled={pending} aria-busy={pending}>
              {#if pending}<Spinner size="sm" />{/if}
              {id ? "Save" : "Create"}
            </Button>
          </div>
        </form>
      </dialog>
    {/snippet}
  </Dialog.Popup>
</Dialog.Root>

<style>
  .root {
    gap: 0;
    inline-size: min(38rem, calc(100% - var(--spacing-xl)));
    padding: 0;
    overflow: hidden;
  }

  .form {
    display: flex;
    flex-direction: column;
    max-block-size: calc(100dvh - var(--spacing-2xl));
  }

  .header {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    padding: var(--spacing-md) var(--spacing-lg);
    border-block-end: 1px solid var(--border);
  }

  .body {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: var(--spacing-xl);
    min-inline-size: 0;
    padding: var(--spacing-lg);
    overflow-y: auto;
  }

  .footer {
    display: flex;
    flex-shrink: 0;
    gap: var(--spacing-sm);
    align-items: center;
    justify-content: flex-end;
    padding: var(--spacing-md) var(--spacing-lg);
    border-block-start: 1px solid var(--border);

    :global(.nds-button) {
      flex: none;
      inline-size: fit-content;
    }
  }

  .error {
    font-size: var(--typography-sm);
    color: var(--danger);
  }

  @media (width < 40rem) {
    .header {
      padding: var(--spacing-md);
    }

    .body {
      padding: var(--spacing-md);
    }

    .footer {
      padding: var(--spacing-sm) var(--spacing-md);
    }
  }
</style>
