export const mergeProps = (a: any, b: any) => {
  let merged = { ...a }

  merged = mergeInto(a, b)

  return merged
}

export const mergeInto = (target: Record<string, any>, props: Record<string, any>) => {
  for (const propKey in props) {
    const propValue = props[propKey]

    switch (propKey) {
      case 'style':
        target[propKey] = mergeStyles(target.style, propValue)
        break
      case 'class':
        target[propKey] = [target.class, propValue]
        break
      default:
        if (isEventHandler(propKey, propValue)) {
          target[propKey] = mergeEventHandlers(target[propKey], propValue)
        } else target[propKey] = propValue
    }
  }

  return target
}

const mergeStyles = (
  ourStyle: string | undefined | null,
  theirStyle: string | undefined | null,
) => {
  if (ourStyle) {
    if (!theirStyle) return ourStyle
    return ourStyle + ' ' + theirStyle
  }

  return theirStyle
}

const isEventHandler = (key: string, value: unknown) =>
  key.charCodeAt(0) === 111 && key.charCodeAt(1) === 110 && typeof value === 'function'

const mergeEventHandlers = (
  ourEventHandler: Function | undefined,
  theirEventHandler?: Function | undefined,
) => {
  if (theirEventHandler) {
    return (...args: any[]) => {
      theirEventHandler(...args)
      ourEventHandler?.(...args)
    }
  }

  return ourEventHandler
}
