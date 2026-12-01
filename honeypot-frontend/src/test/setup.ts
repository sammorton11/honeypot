import { server } from './mocks/server'
import { beforeAll, afterEach, afterAll, vi } from 'vitest'

// Vitest 4 + jsdom does not fully initialise window.localStorage.
// Provide a plain in-memory implementation with a working clear().
const _store: Record<string, string> = {}
vi.stubGlobal('localStorage', {
  getItem: (k: string) => _store[k] ?? null,
  setItem: (k: string, v: string) => { _store[k] = String(v) },
  removeItem: (k: string) => { delete _store[k] },
  clear: () => { for (const k in _store) delete _store[k] },
  get length() { return Object.keys(_store).length },
  key: (i: number) => Object.keys(_store)[i] ?? null,
})

beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterEach(() => server.resetHandlers())
afterAll(() => server.close())
