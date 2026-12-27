import { getContext, setContext } from "svelte"

import type { DeviceGroupDTO } from "#api"

const DEVICE_GROUPS_CONTEXT_KEY = Symbol("device-groups")

export interface DeviceGroupsContext {
  readonly groups: DeviceGroupDTO[]
  readonly workspaceId: number
  openCreateDialog: () => void
}

export const setDeviceGroupsContext = (context: DeviceGroupsContext) =>
  setContext(DEVICE_GROUPS_CONTEXT_KEY, context)

export const getDeviceGroupsContext = () =>
  getContext<DeviceGroupsContext>(DEVICE_GROUPS_CONTEXT_KEY)
