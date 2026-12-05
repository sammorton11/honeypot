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
    <div class="wallpaper-layer" />
    <div class="glass-card">
      <div class="card-header">
        <span class="dot red" /><span class="dot yellow" /><span class="dot green" />
      </div>
      <h1>HoneyTrap</h1>
      <p class="subtitle">SSH · Telnet honeypot dashboard</p>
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
  background-color: var(--bg);
  position: relative;
  overflow: hidden;
}

.wallpaper-layer {
  position: absolute;
  inset: 0;
  background-image: var(--wp-custom, var(--wallpaper));
  background-size: cover;
  background-position: center;
  opacity: var(--wp-opacity, 0.18);
  pointer-events: none;
}

.glass-card {
  position: relative;
  background: color-mix(in srgb, var(--surface) 70%, transparent);
  backdrop-filter: blur(var(--wp-blur, 12px));
  -webkit-backdrop-filter: blur(var(--wp-blur, 12px));
  border: 1px solid color-mix(in srgb, var(--overlay) 60%, transparent);
  border-radius: 12px;
  padding: 2rem 2.5rem;
  min-width: 320px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.4);
}

.card-header {
  display: flex;
  gap: 6px;
  align-self: flex-start;
  margin-bottom: 0.5rem;
}

.dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
}
.dot.red    { background: var(--red); }
.dot.yellow { background: var(--yellow); }
.dot.green  { background: var(--green); }

h1 {
  font-size: 1.75rem;
  font-weight: 700;
  color: var(--text);
  letter-spacing: -0.5px;
}

.subtitle {
  color: var(--text-dim);
  font-size: 0.8rem;
  margin-bottom: 0.5rem;
}

.status {
  color: var(--text-dim);
  font-size: 0.75rem;
}

.error {
  color: var(--red);
  font-size: 0.75rem;
}
</style>
