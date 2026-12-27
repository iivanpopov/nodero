type Props = Record<string, unknown>
type EventHandler = (...args: unknown[]) => unknown

export const mergeProps = <T extends object, U extends object>(a: T, b: U): Props => {
  const merged: Props = { ...(a as Props) }

  return mergeInto(merged, b as Props)
}

export const mergeInto = (target: Props, props: Props): Props => {
  for (const propKey in props) {
    const propValue = props[propKey]

    switch (propKey) {
      case "style":
        target[propKey] = mergeStyles(
          target.style as string | undefined | null,
          propValue as string | undefined | null,
        )
        break
      case "class":
        if (target.class === undefined) {
          target[propKey] = propValue
        } else if (propValue !== undefined) {
          target[propKey] = [target.class, propValue]
        }
        break
      default:
        if (isEventHandler(propKey, propValue)) {
          target[propKey] = mergeEventHandlers(
            typeof target[propKey] === "function" ? (target[propKey] as EventHandler) : undefined,
            propValue,
          )
        } else if (!(propValue === undefined && typeof target[propKey] === "function")) {
          target[propKey] = propValue
        }
    }
  }

  const targetWithSymbols = target as Record<PropertyKey, unknown>
  const propsWithSymbols = props as Record<PropertyKey, unknown>
  for (const sym of Object.getOwnPropertySymbols(props)) {
    targetWithSymbols[sym] = propsWithSymbols[sym]
  }

  return target
}

const normalizeStyle = (style: string) => style.trim().replace(/;+\s*$/, "")

const mergeStyles = (
  ourStyle: string | undefined | null,
  theirStyle: string | undefined | null,
) => {
  const left = ourStyle ? normalizeStyle(ourStyle) : ""
  const right = theirStyle ? normalizeStyle(theirStyle) : ""

  if (left && right) return `${left}; ${right}`
  return left || right || undefined
}

const isEventHandler = (key: string, value: unknown): value is EventHandler =>
  key.charCodeAt(0) === 111 && key.charCodeAt(1) === 110 && typeof value === "function"

const mergeEventHandlers = (
  ourEventHandler: EventHandler | undefined,
  theirEventHandler?: EventHandler | undefined,
) => {
  if (theirEventHandler) {
    return (...args: unknown[]) => {
      theirEventHandler(...args)
      ourEventHandler?.(...args)
    }
  }

  return ourEventHandler
}
