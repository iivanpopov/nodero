import { createContext } from "svelte"

import type { WorkspaceDTO } from "#api"

export interface WorkspaceContext {
  readonly workspaces: readonly WorkspaceDTO[]
  readonly activeWorkspace: WorkspaceDTO | undefined
  readonly activeWorkspaceId: string | undefined
}

export const [getWorkspaceContext, setWorkspaceContext] = createContext<WorkspaceContext>()
