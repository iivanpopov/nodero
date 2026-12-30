<script lang="ts">
  import { createQuery } from "@tanstack/svelte-query"

  import { getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions } from "#api"

  import type { ScheduleAssignment } from "../lib/draft.svelte.ts"
  import ScheduleFields from "./schedule-fields.svelte"
  import ScheduleSelect from "./schedule-select.svelte"

  interface Props {
    workspaceId: number
    assignment: ScheduleAssignment
  }

  let { workspaceId, assignment }: Props = $props()

  const schedulesQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions({ path: { workspace_id: workspaceId } }),
  )
</script>

<ScheduleSelect
  {workspaceId}
  schedules={schedulesQuery.data ?? []}
  isPending={schedulesQuery.isPending}
  isError={schedulesQuery.isError}
  choice={assignment.choice}
  onCreate={() => (assignment.choice = "new")}
  onChange={(choice) => (assignment.choice = choice)}
/>
{#if assignment.choice === "new"}
  <ScheduleFields draft={assignment.draft} />
{/if}
