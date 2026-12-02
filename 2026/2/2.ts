import { readFile } from '../utils.ts'

const instructions = readFile('2/input.txt').trim()
const COLORS = 'roygbv'
const COLOR_COUNT = COLORS.length

// Util
const getDistance = (currentPosition: number, targetColor: string): number => {
  const targetPosition = COLORS.indexOf(targetColor)
  return (targetPosition - (currentPosition % COLOR_COUNT) + COLOR_COUNT) % COLOR_COUNT || COLOR_COUNT
}

// Part 1
const calculateDistance = (instructions: string): number => {
  let position = 0

  for (const instruction of instructions) {
    position += getDistance(position, instruction)
  }

  return position
}

console.log('Part 1:', calculateDistance(instructions))

// Part 2
const calculateMaxDistance = (instructions: string) => {
  const remaining = new Map(
    [...COLORS].map(color => [color, [...instructions].filter(instruction => instruction === color).length]),
  )

  let position = 0
  const rearranged: string[] = []
  let instructionsLeft = instructions.length

  while (instructionsLeft > 0) {
    let bestColor = ''
    let bestDistance = 0

    for (const color of COLORS) {
      if (!remaining.get(color)) continue

      const distance = getDistance(position, color)

      if (distance > bestDistance) {
        bestDistance = distance
        bestColor = color
      }
    }

    position += bestDistance
    rearranged.push(bestColor)

    remaining.set(bestColor, remaining.get(bestColor)! - 1)
    instructionsLeft--
  }

  return {
    distance: position,
    rearranged: rearranged.join(''),
  }
}

const result = calculateMaxDistance(instructions)

console.log('Part 2:', result.distance)
