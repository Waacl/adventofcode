import { readFile } from '../utils.ts'

const map = readFile('3/input.txt')
const CORNER = '#'

const parseMapIntoRows = (raw: string): string[] => raw.split(/\r?\n/)

const rows = parseMapIntoRows(map)

const getCorners = (row: string): number[] => [...row.matchAll(new RegExp(CORNER, 'g'))].map(match => match.index!)

const totalCorners = rows.map(row => {
  const corners = getCorners(row)
  console.log(`Row: ${row} - corners: ${corners}`)
  return corners
})

// Part 1
const countSquares = (rows: number[][]): number => {
  let squares = 0

  for (let top = 0; top < rows.length; top++) {
    for (let bottom = top + 1; bottom < rows.length; bottom++) {
      const size = bottom - top

      const topCorners = new Set(rows[top])
      const bottomCorners = new Set(rows[bottom])

      for (const left of rows[top]) {
        const right = left + size

        if (topCorners.has(right) && bottomCorners.has(left) && bottomCorners.has(right)) {
          squares++
        }
      }
    }
  }

  return squares
}

console.log('Part 1, total squares:', countSquares(totalCorners))

// Part 2

type CornerCoordinates = {
  x: number
  y: number
}

const getCornersCoordinates = (rows: string[]): CornerCoordinates[] =>
  rows.flatMap((row, y) => getCorners(row).map(x => ({ x, y })))

type Diagonal = {
  x: number
  y: number
}

const countSquaresByCoordinates = (points: CornerCoordinates[]): number => {
  const diagonals = new Map<string, Diagonal[]>()

  for (let i = 0; i < points.length; i++) {
    for (let j = i + 1; j < points.length; j++) {
      const a = points[i]
      const b = points[j]

      const x = b.x - a.x
      const y = b.y - a.y

      const midpointX = a.x + b.x
      const midpointY = a.y + b.y
      const lengthSquared = x * x + y * y

      const key = `${midpointX},${midpointY},${lengthSquared}`

      if (!diagonals.has(key)) {
        diagonals.set(key, [])
      }

      const existing = diagonals.get(key) ?? []
      existing.push({ x, y })
      diagonals.set(key, existing)
    }
  }

  let squares = 0

  for (const group of diagonals.values()) {
    for (let i = 0; i < group.length; i++) {
      for (let j = i + 1; j < group.length; j++) {
        const a = group[i]
        const b = group[j]

        if (a.x * b.x + a.y * b.y === 0) {
          console.log(`Square coordinates: ax ${a.x} bx ${b.x} ay ${a.y} by ${b.y}`)
          squares++
        }
      }
    }
  }

  return squares
}

console.log('Part 2, total squares:', countSquaresByCoordinates(getCornersCoordinates(rows)))
