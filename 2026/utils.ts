import { readFileSync } from 'node:fs'
import { join } from 'node:path'

export const readFile = (filename: string) => readFileSync(join(import.meta.dirname, filename), 'utf-8').trim()
