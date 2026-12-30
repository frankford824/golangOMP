import { readAssetMotionTokens } from './tokens'

// Keep text at its real aspect ratio. A short shift towards the source cell
// gives the panel an origin without resizing a whole spreadsheet to a chip.
function ledgerMotion(surface: HTMLElement, origin: HTMLElement, backdrop: HTMLElement | null, reverse: boolean) {
  const from = origin.getBoundingClientRect()
  const to = surface.getBoundingClientRect()
  const offset = (delta: number) => Math.max(-14, Math.min(14, delta * 0.06))
  const x = offset(from.left + from.width / 2 - to.left - to.width / 2)
  const y = offset(from.top + from.height / 2 - to.top - to.height / 2)
  const tokens = readAssetMotionTokens(surface)
  const options: KeyframeAnimationOptions = {
    duration: reverse ? tokens.exit : tokens.enter,
    easing: reverse ? tokens.easeExit : tokens.easeEnter,
    fill: reverse ? 'forwards' : 'backwards',
  }
  const start = { opacity: 0, transform: `translate(${x}px, ${y}px) scale(.975)` }
  const end = { opacity: 1, transform: 'none' }
  const animations = [surface.animate(reverse ? [end, start] : [start, end], options)]
  if (backdrop) animations.push(backdrop.animate({ opacity: reverse ? [1, 0] : [0, 1] }, options))
  return animations
}

export function ledgerOpenMotion(surface: HTMLElement, origin: HTMLElement, backdrop: HTMLElement | null) {
  return ledgerMotion(surface, origin, backdrop, false)
}

export function ledgerCloseMotion(surface: HTMLElement, origin: HTMLElement, backdrop: HTMLElement | null) {
  return ledgerMotion(surface, origin, backdrop, true)
}
