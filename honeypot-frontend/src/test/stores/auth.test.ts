import { describe, test, expect, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'

describe('auth store', () => {
  beforeEach(() => {
    localStorage.clear()
    setActivePinia(createPinia())
  })

  test('login() saves key to store and localStorage', () => {
    const auth = useAuthStore()
    auth.login('my-secret-key')
    expect(auth.apiKey).toBe('my-secret-key')
    expect(localStorage.getItem('apiKey')).toBe('my-secret-key')
  })

  test('logout() clears key from store and localStorage', () => {
    localStorage.setItem('apiKey', 'existing-key')
    const auth = useAuthStore()
    auth.logout()
    expect(auth.apiKey).toBe('')
    expect(localStorage.getItem('apiKey')).toBeNull()
  })

  test('store initialises from existing localStorage key', () => {
    localStorage.setItem('apiKey', 'persisted-key')
    const auth = useAuthStore()
    expect(auth.apiKey).toBe('persisted-key')
  })
})
