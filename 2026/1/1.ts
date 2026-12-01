import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const input = readFileSync(join(import.meta.dirname, 'input.txt'), 'utf-8')
const parseIds = (raw: string): number[] =>
  raw
    .split(/\r?\n/)
    .flatMap(line => line.match(/\d+/g) ?? [])
    .map(Number)

const countIds = (ids: number[]): Map<number, number> => {
  return ids.reduce((result, id) => {
    result.set(id, (result.get(id) ?? 0) + 1)
    return result
  }, new Map<number, number>())
}

const rankIds = (map: Map<number, number>): number[] =>
  [...map.entries()].sort((a, b) => b[1] - a[1] || a[0] - b[0]).map(([id]) => id)

const idsMostCommonFirst = rankIds(countIds(parseIds(input)))

const product = (ids: number[]): number => ids.reduce((a, b) => a * b, 1)

// #1
// In this list, the three most common IDs are 76, 57, and 43.
// Surely, these are the IDs for the gizmos, contraptions, and apparatuses!
// (Multiplying these IDs together gives 186276.)

// Analyze your list of IDs.
// What do you get if you multiply together the three IDs which appear most often?
console.log('part 1:', product(idsMostCommonFirst.slice(0, 3)))

// #2
// This time, you'll need to identify the three least common IDs in the list.
// In the example list above, the three least common IDs are 45, 78, and 55;
// these multiply together to produce 193050.

// Analyze your list of IDs again.
// What do you get if you multiply together the three IDs which appear least often?
console.log('part 2:', product(idsMostCommonFirst.slice(-3)))
