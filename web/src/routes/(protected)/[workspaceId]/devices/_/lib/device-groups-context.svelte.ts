import { createContext } from "svelte"

import type { DeviceGroupDTO } from "#api"

export interface DeviceGroupsContext {
  readonly groups: DeviceGroupDTO[]
  readonly workspaceId: number
  openCreateDialog: () => void
}

export const [getDeviceGroupsContext, setDeviceGroupsContext] = createContext<DeviceGroupsContext>()
