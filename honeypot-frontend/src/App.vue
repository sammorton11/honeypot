<script setup lang="ts">
import { onMounted } from 'vue'

const DB_NAME = 'honeytrap'
const STORE   = 'wallpaper'

function applyTheme() {
  const theme = localStorage.getItem('ht-theme') ?? 'mocha'
  document.documentElement.setAttribute('data-theme', theme)
}

function applyWallpaperVars() {
  const opacity = localStorage.getItem('ht-wp-opacity') ?? '0.18'
  const blur    = localStorage.getItem('ht-wp-blur')    ?? '12'
  document.documentElement.style.setProperty('--wp-opacity', opacity)
  document.documentElement.style.setProperty('--wp-blur', `${blur}px`)
}

async function applyCustomWallpaper() {
  try {
    const db = await openDB()
    const tx = db.transaction(STORE, 'readonly')
    const req = tx.objectStore(STORE).get('bg')
    req.onsuccess = () => {
      if (req.result) {
        const url = URL.createObjectURL(req.result as Blob)
        document.documentElement.style.setProperty('--wp-custom', `url("${url}")`)
      }
    }
  } catch { /* IndexedDB unavailable */ }
}

function openDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, 1)
    req.onupgradeneeded = () => req.result.createObjectStore(STORE)
    req.onsuccess = () => resolve(req.result)
    req.onerror   = () => reject(req.error)
  })
}

onMounted(() => {
  applyTheme()
  applyWallpaperVars()
  applyCustomWallpaper()
})
</script>

<template>
  <router-view />
</template>
