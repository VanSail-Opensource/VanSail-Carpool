export type DiceFace = 1 | 2 | 3 | 4 | 5 | 6

function parseMinor(value?: string): bigint | null {
  if (!value || !/^-?\d+$/.test(value.trim())) return null
  return BigInt(value.trim())
}

export function rewardToDiceFace(rewardMinor?: string, minMinor?: string, maxMinor?: string): DiceFace {
  const reward = parseMinor(rewardMinor)
  if (reward === null) return 6
  const min = parseMinor(minMinor)
  const max = parseMinor(maxMinor)
  if (min !== null && max !== null && max > min) {
    const clamped = reward < min ? min : reward > max ? max : reward
    const span = max - min
    const scaled = Number(((clamped - min) * 5n) / span)
    return (Math.min(5, Math.max(0, scaled)) + 1) as DiceFace
  }
  if (min !== null && max !== null && min === max && reward > 0n) return 6
  const positive = reward < 0n ? -reward : reward
  return (Number(positive % 6n) + 1) as DiceFace
}
