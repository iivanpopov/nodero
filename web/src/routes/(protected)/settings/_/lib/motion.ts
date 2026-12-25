import { LOCALSTORAGE_REDUCE_MOTION } from "#routes/_/constants/motion.ts"

export const getReduceMotion = () => localStorage.getItem(LOCALSTORAGE_REDUCE_MOTION) === "true"

export const setReduceMotion = async (element: HTMLInputElement) => {
  if (!element.checked) {
    localStorage.removeItem(LOCALSTORAGE_REDUCE_MOTION)
    delete document.documentElement.dataset.motion
    return
  }

  localStorage.setItem(LOCALSTORAGE_REDUCE_MOTION, "true")

  // WHY: Let the toggle's own transition finish before disabling all transitions globally.
  await Promise.allSettled(
    element.getAnimations({ subtree: true }).map((animation) => animation.finished),
  )

  if (element.checked) document.documentElement.dataset.motion = "reduced"
}
