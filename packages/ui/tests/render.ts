import type { Component, MountOptions } from "svelte"
import { flushSync, mount, unmount } from "svelte"

interface Mounted {
  instance: Record<string, unknown>
  target: HTMLDivElement
}

const mounted = new Set<Mounted>()

export const cleanup = () => {
  for (const entry of mounted) {
    unmount(entry.instance)
    entry.target.remove()
  }
  mounted.clear()
}

export const render = <Props extends object>(component: Component<Props>, props?: Props) => {
  const target = document.createElement("div")
  document.body.append(target)

  let instance: Record<string, unknown>
  try {
    instance = mount(component, { target, props } as MountOptions<Props>)
    flushSync()
  } catch (error) {
    target.remove()
    throw error
  }

  const entry: Mounted = { instance, target }
  mounted.add(entry)

  return {
    unmount: () => {
      if (!mounted.delete(entry)) return
      unmount(entry.instance)
      entry.target.remove()
    },
  }
}
