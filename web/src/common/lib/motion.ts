const LOCALSTORAGE_REDUCE_MOTION = "nodero_reduce_motion"

let motionRequestId = 0

export const getReduceMotion = () => localStorage.getItem(LOCALSTORAGE_REDUCE_MOTION) === "true"

export const setReduceMotion = async (enabled: boolean, element?: HTMLElement) => {
  const requestId = ++motionRequestId

  if (!enabled) {
    localStorage.removeItem(LOCALSTORAGE_REDUCE_MOTION)
    delete document.documentElement.dataset.motion
    return
  }

  localStorage.setItem(LOCALSTORAGE_REDUCE_MOTION, "true")

  if (element) {
    // WHY: Let the toggle's own transition finish before disabling all transitions globally.
    await Promise.allSettled(
      element.getAnimations({ subtree: true }).map((animation) => animation.finished),
    )
    if (requestId !== motionRequestId) return
  }

  document.documentElement.dataset.motion = "reduced"
}
