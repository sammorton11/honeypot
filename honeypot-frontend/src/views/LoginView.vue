<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { GoogleLogin } from 'vue3-google-login'

const router = useRouter()
const auth = useAuthStore()
const error = ref('')
const loading = ref(false)

async function handleCredential(response: { credential: string }) {
  loading.value = true
  error.value = ''
  try {
    const res = await fetch('/api/auth/google', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ credential: response.credential }),
    })
    if (res.ok) {
      const { token } = await res.json()
      auth.login(token)
      router.push('/dashboard')
    } else if (res.status === 403) {
      error.value = 'Google account not authorized'
    } else {
      error.value = `Error (${res.status}) — is the backend running?`
    }
  } catch {
    error.value = 'Connection failed — is the backend running?'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <div class="login-content">
      <h1>HoneyTrap</h1>
      <p class="subtitle">SSH Honeypot Dashboard</p>
      <GoogleLogin
        :callback="handleCredential"
        :button-config="{ theme: 'filled_black', size: 'large', shape: 'pill', text: 'signin_with' }"
      />
      <p v-if="loading" class="status">Authenticating...</p>
      <p v-if="error" class="error">{{ error }}</p>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.login-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.75rem;
}

h1 {
  font-size: 2rem;
  font-weight: 700;
  letter-spacing: -0.5px;
}

.subtitle {
  color: #8b949e;
  font-size: 0.875rem;
  margin-bottom: 1rem;
}

.status {
  color: #8b949e;
  font-size: 0.8rem;
}

.error {
  color: #f85149;
  font-size: 0.8rem;
}
</style>
