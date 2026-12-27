import { goto } from "$app/navigation"
import { resolve } from "$app/paths"

import IconBan from "~icons/hugeicons/ban"
import IconHome from "~icons/hugeicons/home-09"
import IconLaptop from "~icons/hugeicons/laptop"
import IconSettings from "~icons/hugeicons/settings-01"

import { getApiV1WorkspacesQueryKey } from "#api"
import { queryClient } from "#common/lib/query-client.ts"

export const openCreatedWorkspace = async (workspaceId: string) => {
  await queryClient.invalidateQueries({ queryKey: getApiV1WorkspacesQueryKey() })
  await goto(resolve("/(protected)/[workspaceId]", { workspaceId }))
}

export const isNavItemActive = (pathname: string, href: string, isHome = false) =>
  pathname === href || (!isHome && pathname.startsWith(`${href}/`))

export const getWorkspaceNavItems = (workspaceId?: string) => {
  if (!workspaceId) {
    return [{ href: resolve("/(protected)"), label: "Home", icon: IconHome, isHome: true }]
  }

  return [
    {
      href: resolve("/(protected)/[workspaceId]", { workspaceId }),
      label: "Home",
      icon: IconHome,
      isHome: true,
    },
    {
      href: resolve("/(protected)/[workspaceId]/devices", { workspaceId }),
      label: "Device groups",
      icon: IconLaptop,
      isHome: false,
    },
    {
      href: resolve("/(protected)/[workspaceId]/rules", { workspaceId }),
      label: "Rule groups",
      icon: IconBan,
      isHome: false,
    },
    {
      href: resolve("/(protected)/[workspaceId]/settings", { workspaceId }),
      label: "Workspace settings",
      icon: IconSettings,
      isHome: false,
    },
  ]
}
