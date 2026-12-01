import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAuthStore = defineStore('auth', () => {
  const apiKey = ref(localStorage.getItem('apiKey') ?? '')

  function login(key: string) {
    apiKey.value = key
    localStorage.setItem('apiKey', key)
  }

  function logout() {
    apiKey.value = ''
    localStorage.removeItem('apiKey')
  }

  return { apiKey, login, logout }
})
