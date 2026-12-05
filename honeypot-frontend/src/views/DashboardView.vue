<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { Bar } from 'vue-chartjs'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  BarElement,
  Tooltip,
} from 'chart.js'

ChartJS.register(CategoryScale, LinearScale, BarElement, Tooltip)

// ── Types ────────────────────────────────────────────────
interface Attempt {
  id: number
  address: string
  network: string
  protocol: string
  message: string
  country: string
  city: string
  created_at: string
}

type Theme  = 'mocha' | 'gruvbox' | 'tokyo' | 'rose'
type SortBy = 'time' | 'ip' | 'protocol' | 'country'
type SortDir = 'asc' | 'desc'
type ChartRange = '24h' | '7d'

// ── State ────────────────────────────────────────────────
const router = useRouter()
const auth   = useAuthStore()

const attempts    = ref<Attempt[]>([])
const loading     = ref(false)
const error       = ref('')
const filterText  = ref('')
const sortBy      = ref<SortBy>('time')
const sortDir     = ref<SortDir>('desc')
const chartRange  = ref<ChartRange>('24h')
const showSettings = ref(false)
const clearConfirm = ref('')

// Theme & wallpaper
const theme      = ref<Theme>((localStorage.getItem('ht-theme') as Theme) ?? 'mocha')
const wpOpacity  = ref(Number(localStorage.getItem('ht-wp-opacity') ?? '0.18'))
const wpBlur     = ref(Number(localStorage.getItem('ht-wp-blur')    ?? '12'))
const wpCustom   = ref(false)

// Clock
const clockStr = ref('')
let clockTimer: ReturnType<typeof setInterval>

// IndexedDB
const DB_NAME = 'honeytrap'
const DB_STORE = 'wallpaper'

// ── Auth header ───────────────────────────────────────────
const authHeaders = computed(() => ({ 'X-API-KEY': auth.apiKey }))

// ── Fetch ─────────────────────────────────────────────────
async function fetchAttempts() {
  loading.value = true
  error.value = ''
  try {
    const res = await fetch('/api/attempts', { headers: authHeaders.value })
    if (res.status === 401) { auth.logout(); router.push('/login'); return }
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    attempts.value = await res.json()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

async function deleteAttempt(id: number) {
  await fetch(`/api/attempt/${id}`, { method: 'DELETE', headers: authHeaders.value })
  attempts.value = attempts.value.filter((a) => a.id !== id)
}

async function deleteAll() {
  if (clearConfirm.value !== 'clear') return
  await fetch('/api/attempts', { method: 'DELETE', headers: authHeaders.value })
  attempts.value = []
  clearConfirm.value = ''
  showSettings.value = false
}

async function copy(text: string) {
  await navigator.clipboard.writeText(text)
}

// ── Protocol classification ───────────────────────────────
function classifyProtocol(proto: string, msg: string): string {
  if (!msg) return proto === 'ssh' ? 'ssh' : (proto || 'unknown')
  const m = msg.trimStart()
  if (/^(GET|POST|PUT|DELETE|HEAD|OPTIONS|CONNECT|PATCH) /i.test(m)) return 'http'
  if (m.startsWith('SSH-'))  return 'ssh'
  if (m.startsWith('MGLNDD')) return 'masscan'
  return proto || 'unknown'
}

function protoClass(proto: string, msg: string): string {
  return classifyProtocol(proto, msg)
}

// ── Message rendering ─────────────────────────────────────
function renderMsg(msg: string): string {
  return (msg ?? '').replace(/__/g, ' ')
}

// ── Stats ─────────────────────────────────────────────────
const totalAttempts = computed(() => attempts.value.length)

const uniqueIPs = computed(
  () => new Set(attempts.value.map((a) => a.address.split(':')[0])).size,
)

const lastSeen = computed(() => {
  const latest = attempts.value[0]
  if (!latest) return '—'
  return new Date(latest.created_at).toLocaleString()
})

// Tally attempts by classified protocol, sorted highest first
const protocolCounts = computed(() => {
  const tally = new Map<string, number>()
  for (const a of attempts.value) {
    const proto = classifyProtocol(a.protocol ?? '', a.message ?? '')
    tally.set(proto, (tally.get(proto) ?? 0) + 1)
  }
  return [...tally.entries()].sort((a, b) => b[1] - a[1])
})

// ── Top attackers ─────────────────────────────────────────
const topAttackers = computed(() => {
  const counts = new Map<string, { count: number; protocol: string; country: string; city: string }>()
  for (const a of attempts.value) {
    const ip = a.address.split(':')[0] ?? a.address
    const existing = counts.get(ip)
    if (existing) {
      existing.count++
    } else {
      counts.set(ip, { count: 1, protocol: classifyProtocol(a.protocol ?? '', a.message ?? ''), country: a.country || '?', city: a.city || '' })
    }
  }
  return [...counts.entries()]
    .sort((a, b) => b[1].count - a[1].count)
    .slice(0, 8)
    .map(([ip, d]) => ({ ip, ...d }))
})

// ── Filter + sort table ───────────────────────────────────
const filteredAttempts = computed(() => {
  let list = attempts.value
  const q = filterText.value.trim().toLowerCase()
  if (q) {
    list = list.filter((a) =>
      a.address.includes(q) ||
      (a.country ?? '').toLowerCase().includes(q) ||
      (a.city ?? '').toLowerCase().includes(q) ||
      (a.message ?? '').toLowerCase().includes(q) ||
      classifyProtocol(a.protocol, a.message).includes(q),
    )
  }
  return [...list].sort((a, b) => {
    let av: string | number, bv: string | number
    if (sortBy.value === 'time') {
      av = new Date(a.created_at).getTime()
      bv = new Date(b.created_at).getTime()
    } else if (sortBy.value === 'ip') {
      av = a.address; bv = b.address
    } else if (sortBy.value === 'protocol') {
      av = classifyProtocol(a.protocol, a.message)
      bv = classifyProtocol(b.protocol, b.message)
    } else {
      av = a.country ?? ''; bv = b.country ?? ''
    }
    if (av < bv) return sortDir.value === 'asc' ? -1 : 1
    if (av > bv) return sortDir.value === 'asc' ? 1 : -1
    return 0
  })
})

function toggleSort(col: SortBy) {
  if (sortBy.value === col) {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortBy.value = col
    sortDir.value = 'desc'
  }
}

function sortIcon(col: SortBy) {
  if (sortBy.value !== col) return '⇅'
  return sortDir.value === 'asc' ? '↑' : '↓'
}

// ── CSV export ────────────────────────────────────────────
function exportCSV() {
  const headers = ['ID', 'IP', 'Protocol', 'Country', 'City', 'Message', 'Time']
  const rows = attempts.value.map((a) =>
    [a.id, a.address, classifyProtocol(a.protocol, a.message), a.country || '',
     a.city || '', a.message || '', new Date(a.created_at).toISOString()]
    .map((f) => `"${String(f).replace(/"/g, '""')}"`)
    .join(','),
  )
  const csv  = [headers.join(','), ...rows].join('\n')
  const blob = new Blob([csv], { type: 'text/csv' })
  const url  = URL.createObjectURL(blob)
  const a    = document.createElement('a')
  a.href     = url
  a.download = `honeytrap-${new Date().toISOString().slice(0, 10)}.csv`
  a.click()
  URL.revokeObjectURL(url)
}

// ── Chart ─────────────────────────────────────────────────
const chartData = computed(() => {
  const now    = new Date()
  const labels: string[] = []
  const data:   number[] = []

  if (chartRange.value === '24h') {
    for (let i = 23; i >= 0; i--) {
      const slot = new Date(now)
      slot.setHours(slot.getHours() - i, 0, 0, 0)
      labels.push(slot.getHours().toString().padStart(2, '0') + ':00')
      data.push(attempts.value.filter((a) => {
        const d = new Date(a.created_at)
        return d.getFullYear() === slot.getFullYear() &&
               d.getMonth()    === slot.getMonth() &&
               d.getDate()     === slot.getDate() &&
               d.getHours()    === slot.getHours()
      }).length)
    }
  } else {
    for (let i = 6; i >= 0; i--) {
      const day = new Date(now)
      day.setDate(day.getDate() - i)
      day.setHours(0, 0, 0, 0)
      const next = new Date(day); next.setDate(next.getDate() + 1)
      labels.push(day.toLocaleDateString(undefined, { weekday: 'short', month: 'numeric', day: 'numeric' }))
      data.push(attempts.value.filter((a) => {
        const d = new Date(a.created_at)
        return d >= day && d < next
      }).length)
    }
  }

  return {
    labels,
    datasets: [{
      label: 'Attacks',
      data,
      backgroundColor: 'var(--accent)',
      borderRadius: 4,
    }],
  }
})

const chartOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  plugins: { legend: { display: false } },
  scales: {
    x: { ticks: { color: 'var(--text-dim)', font: { size: 10 } }, grid: { color: 'var(--overlay)' } },
    y: { ticks: { color: 'var(--text-dim)' }, grid: { color: 'var(--overlay)' }, beginAtZero: true },
  },
}))

// ── Theme ─────────────────────────────────────────────────
function setTheme(t: Theme) {
  theme.value = t
  localStorage.setItem('ht-theme', t)
  document.documentElement.setAttribute('data-theme', t)
}

// ── Wallpaper controls ────────────────────────────────────
function setOpacity(v: number) {
  wpOpacity.value = v
  localStorage.setItem('ht-wp-opacity', String(v))
  document.documentElement.style.setProperty('--wp-opacity', String(v))
}

function setBlur(v: number) {
  wpBlur.value = v
  localStorage.setItem('ht-wp-blur', String(v))
  document.documentElement.style.setProperty('--wp-blur', `${v}px`)
}

function openDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, 1)
    req.onupgradeneeded = () => req.result.createObjectStore(DB_STORE)
    req.onsuccess = () => resolve(req.result)
    req.onerror   = () => reject(req.error)
  })
}

async function saveWallpaper(blob: Blob) {
  const db = await openDB()
  const tx = db.transaction(DB_STORE, 'readwrite')
  tx.objectStore(DB_STORE).put(blob, 'bg')
  const url = URL.createObjectURL(blob)
  document.documentElement.style.setProperty('--wp-custom', `url("${url}")`)
  wpCustom.value = true
}

async function clearWallpaper() {
  const db = await openDB()
  const tx = db.transaction(DB_STORE, 'readwrite')
  tx.objectStore(DB_STORE).delete('bg')
  document.documentElement.style.removeProperty('--wp-custom')
  wpCustom.value = false
}

function pickWallpaper() {
  const input = document.createElement('input')
  input.type = 'file'
  input.accept = 'image/*'
  input.onchange = () => {
    const file = input.files?.[0]
    if (file) saveWallpaper(file)
  }
  input.click()
}

// drag-and-drop on the whole dashboard
let dragTarget: EventTarget | null = null
function onDragEnter(e: DragEvent) { dragTarget = e.target; (e.currentTarget as HTMLElement).classList.add('drag-over') }
function onDragLeave(e: DragEvent) { if (e.target === dragTarget) (e.currentTarget as HTMLElement).classList.remove('drag-over') }
function onDragOver(e: DragEvent) { e.preventDefault() }
function onDrop(e: DragEvent) {
  e.preventDefault()
  ;(e.currentTarget as HTMLElement).classList.remove('drag-over')
  const file = e.dataTransfer?.files[0]
  if (file?.type.startsWith('image/')) saveWallpaper(file)
}

// pywal-style accent extraction
function extractAccent(blob: Blob) {
  const img = new Image()
  const url = URL.createObjectURL(blob)
  img.onload = () => {
    const canvas = document.createElement('canvas')
    canvas.width = 64; canvas.height = 36
    const ctx = canvas.getContext('2d')!
    ctx.drawImage(img, 0, 0, 64, 36)
    const data = ctx.getImageData(0, 0, 64, 36).data
    let r = 0, g = 0, b = 0, n = 0
    for (let i = 0; i < data.length; i += 16) {
      r += data[i] ?? 0; g += data[i+1] ?? 0; b += data[i+2] ?? 0; n++
    }
    r = Math.round(r / n); g = Math.round(g / n); b = Math.round(b / n)
    // boost saturation toward the dominant hue
    const max = Math.max(r, g, b)
    const boost = (c: number) => Math.min(255, Math.round(c + (c === max ? 60 : -20)))
    document.documentElement.style.setProperty(
      '--accent', `rgb(${boost(r)},${boost(g)},${boost(b)})`
    )
    URL.revokeObjectURL(url)
  }
  img.src = url
}

// ── Clock ─────────────────────────────────────────────────
function updateClock() {
  const now = new Date()
  clockStr.value = now.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}

// ── Responsive ───────────────────────────────────────────
const isMobile = ref(window.innerWidth <= 768)
function onResize() { isMobile.value = window.innerWidth <= 768 }

// ── Keyboard ─────────────────────────────────────────────
function onKeyDown(e: KeyboardEvent) {
  if (e.key === 'Escape') showSettings.value = false
}

// ── Lifecycle ─────────────────────────────────────────────
onMounted(async () => {
  await fetchAttempts()
  updateClock()
  clockTimer = setInterval(updateClock, 10000)
  window.addEventListener('resize', onResize)
  document.addEventListener('keydown', onKeyDown)

  // check if custom wallpaper is stored
  try {
    const db = await openDB()
    const tx = db.transaction(DB_STORE, 'readonly')
    const req = tx.objectStore(DB_STORE).get('bg')
    req.onsuccess = () => { wpCustom.value = !!req.result }
  } catch { /* noop */ }
})

onUnmounted(() => {
  clearInterval(clockTimer)
  window.removeEventListener('resize', onResize)
  document.removeEventListener('keydown', onKeyDown)
})

// ── Helpers ───────────────────────────────────────────────
function logout() {
  auth.logout()
  router.push('/login')
}

const themes: { id: Theme; label: string }[] = [
  { id: 'mocha',   label: 'Catppuccin Mocha' },
  { id: 'gruvbox', label: 'Gruvbox Dark' },
  { id: 'tokyo',   label: 'Tokyo Night' },
  { id: 'rose',    label: 'Rosé Pine' },
]
</script>

<template>
  <div
    class="desktop"
    @dragenter="onDragEnter"
    @dragleave="onDragLeave"
    @dragover="onDragOver"
    @drop="onDrop"
  >
    <!-- Wallpaper layer -->
    <div class="wallpaper-layer" />

    <!-- ── Waybar ───────────────────────────────────────── -->
    <nav class="waybar">
      <div class="wb-left">
        <span class="wb-title">HoneyTrap</span>
      </div>
      <div class="wb-right">
        <span class="status-dot" :class="error ? 'err' : 'ok'" />
        <span class="clock">{{ clockStr }}</span>
        <button class="icon-btn" @click="showSettings = !showSettings" title="Themes &amp; Settings">⚙ themes</button>
      </div>
    </nav>

    <!-- ── Main layout ───────────────────────────────────── -->
    <div v-if="loading" class="centered">Loading...</div>
    <div v-else-if="error && !attempts.length" class="centered err-text">{{ error }}</div>

    <main v-else class="layout">

      <!-- ── Left column ───────────────────────────────── -->
      <div class="col-left">

        <!-- Stats -->
        <div class="glass-panel stats-panel">
          <div class="panel-titlebar">
            <span class="panel-title">stats</span>
          </div>
          <div class="stats-grid">
            <div class="stat">
              <div class="stat-val">{{ totalAttempts }}</div>
              <div class="stat-lbl">total attacks</div>
            </div>
            <div class="stat">
              <div class="stat-val">{{ uniqueIPs }}</div>
              <div class="stat-lbl">unique IPs</div>
            </div>
            <div class="stat">
              <div class="stat-val small">{{ lastSeen }}</div>
              <div class="stat-lbl">last seen</div>
            </div>
          </div>
          <div class="proto-breakdown" v-if="protocolCounts.length">
            <span v-for="[proto, count] in protocolCounts" :key="proto" :class="['proto-pill', proto]">
              {{ proto }} <span class="proto-count">{{ count }}</span>
            </span>
          </div>
        </div>

        <!-- Top attackers -->
        <div class="glass-panel attackers-panel">
          <div class="panel-titlebar">
            <span class="panel-title">top attackers</span>
          </div>
          <div class="attackers-list">
            <div v-for="(a, i) in topAttackers" :key="a.ip" class="attacker-row">
              <span class="attacker-rank">{{ i + 1 }}</span>
              <span class="attacker-ip-block mono">
                <span class="attacker-ip">{{ a.ip }}</span>
                <span class="attacker-loc">{{ a.country }}<span v-if="a.city"> · {{ a.city }}</span></span>
              </span>
              <span :class="['proto-pill', a.protocol]">{{ a.protocol }}</span>
              <span class="attacker-count">{{ a.count }}x</span>
            </div>
            <div v-if="!topAttackers.length" class="tail-empty">no data yet...</div>
          </div>
        </div>

      </div>

      <!-- ── Right column ──────────────────────────────── -->
      <div class="col-right">

        <!-- Chart -->
        <div class="glass-panel chart-panel">
          <div class="panel-titlebar">
            <span class="panel-title">activity</span>
            <div class="range-toggle">
              <button :class="{ active: chartRange === '24h' }" @click="chartRange = '24h'">24h</button>
              <button :class="{ active: chartRange === '7d' }"  @click="chartRange = '7d'">7d</button>
            </div>
          </div>
          <div class="chart-wrap">
            <Bar :data="chartData" :options="chartOptions" />
          </div>
        </div>

        <!-- Attempts table -->
        <div class="glass-panel table-panel">
          <div class="panel-titlebar">
            <span class="panel-title">attempts</span>
            <div class="table-toolbar">
              <input
                v-model="filterText"
                class="filter-input"
                placeholder="filter..."
                autocomplete="off"
              />
              <button class="keycap" @click="exportCSV" :disabled="!attempts.length">Export CSV</button>
            </div>
          </div>
          <!-- Desktop table -->
          <div v-if="!isMobile" class="table-wrap">
            <table>
              <thead>
                <tr>
                  <th @click="toggleSort('ip')">IP <span class="sort-icon">{{ sortIcon('ip') }}</span></th>
                  <th @click="toggleSort('protocol')">Protocol <span class="sort-icon">{{ sortIcon('protocol') }}</span></th>
                  <th @click="toggleSort('country')">Country <span class="sort-icon">{{ sortIcon('country') }}</span></th>
                  <th>City</th>
                  <th>Message</th>
                  <th @click="toggleSort('time')">Time <span class="sort-icon">{{ sortIcon('time') }}</span></th>
                  <th></th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="a in filteredAttempts" :key="a.id">
                  <td class="mono">{{ a.address }}</td>
                  <td><span :class="['proto-pill', protoClass(a.protocol, a.message)]">{{ classifyProtocol(a.protocol, a.message) }}</span></td>
                  <td>{{ a.country || '—' }}</td>
                  <td>{{ a.city || '—' }}</td>
                  <td class="mono message-cell">
                    <span class="msg-wrap">
                      <span class="msg-truncated">{{ renderMsg(a.message) || '—' }}</span>
                      <div v-if="a.message" class="msg-popup">
                        <div class="msg-popup-text">{{ renderMsg(a.message) }}</div>
                        <button class="keycap small" @click.stop="copy(a.message)">Copy</button>
                      </div>
                    </span>
                  </td>
                  <td class="time">{{ new Date(a.created_at).toLocaleString() }}</td>
                  <td><button class="btn-delete" @click="deleteAttempt(a.id)">✕</button></td>
                </tr>
                <tr v-if="!filteredAttempts.length">
                  <td colspan="7" class="empty">no attempts recorded</td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Mobile cards -->
          <div v-if="isMobile" class="mobile-cards">
            <div v-for="a in filteredAttempts" :key="a.id" class="attempt-card">
              <div class="card-header">
                <span class="mono card-ip">{{ a.address.split(':')[0] }}</span>
                <span :class="['proto-pill', protoClass(a.protocol, a.message)]">{{ classifyProtocol(a.protocol, a.message) }}</span>
                <button class="btn-delete" @click="deleteAttempt(a.id)">✕</button>
              </div>
              <div class="card-meta">
                <span>{{ a.country || '—' }}<span v-if="a.city"> · {{ a.city }}</span></span>
                <span class="card-time">{{ new Date(a.created_at).toLocaleString() }}</span>
              </div>
              <div v-if="a.message" class="card-message mono">{{ renderMsg(a.message) }}</div>
            </div>
            <div v-if="!filteredAttempts.length" class="empty" style="padding: 2rem; text-align: center;">no attempts recorded</div>
          </div>
        </div>

      </div>
    </main>

    <!-- ── Settings popover ──────────────────────────────── -->
    <Transition name="settings">
      <div v-if="showSettings" class="settings-overlay" @click.self="showSettings = false">
        <div class="settings-panel glass-panel">
          <div class="panel-titlebar">
            <span class="panel-title">settings</span>
            <button class="icon-btn" @click="showSettings = false" style="margin-left:auto" title="close">✕</button>
          </div>

          <section>
            <h3>Theme</h3>
            <div class="theme-grid">
              <button
                v-for="t in themes"
                :key="t.id"
                :class="['theme-btn', 'keycap', { active: theme === t.id }]"
                :data-theme-preview="t.id"
                @click="setTheme(t.id)"
              >{{ t.label }}</button>
            </div>
          </section>

          <section>
            <h3>Wallpaper</h3>
            <div class="wp-actions">
              <button class="keycap" @click="pickWallpaper">Pick image</button>
              <button class="keycap" :disabled="!wpCustom" @click="clearWallpaper">Clear custom</button>
            </div>
            <p class="hint">Or drag &amp; drop an image anywhere</p>
            <label class="slider-label">
              Opacity: {{ Math.round(wpOpacity * 100) }}%
              <input type="range" min="0" max="1" step="0.01"
                :value="wpOpacity"
                @input="setOpacity(Number(($event.target as HTMLInputElement).value))"
              />
            </label>
            <label class="slider-label">
              Blur: {{ wpBlur }}px
              <input type="range" min="0" max="40" step="1"
                :value="wpBlur"
                @input="setBlur(Number(($event.target as HTMLInputElement).value))"
              />
            </label>
          </section>

          <section class="danger-section">
            <h3>Danger</h3>
            <label class="slider-label">
              Type "clear" to confirm:
              <input v-model="clearConfirm" class="filter-input" placeholder="clear" />
            </label>
            <div class="danger-actions">
              <button
                class="keycap danger"
                :disabled="clearConfirm !== 'clear'"
                @click="deleteAll"
              >Clear All Data</button>
              <button class="keycap" @click="logout">Logout</button>
            </div>
          </section>
        </div>
      </div>
    </Transition>

    <!-- Drop overlay -->
    <div class="drop-hint">Drop image to set wallpaper</div>
  </div>
</template>

<style scoped>
/* ── Desktop shell ──────────────────────────────────────── */
.desktop {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  position: relative;
  overflow-x: hidden;
}

.desktop.drag-over .drop-hint { opacity: 1; pointer-events: none; }

.wallpaper-layer {
  position: fixed;
  inset: 0;
  background-image: var(--wp-custom, var(--wallpaper));
  background-size: cover;
  background-position: center;
  opacity: var(--wp-opacity, 0.18);
  pointer-events: none;
  z-index: 0;
}

.drop-hint {
  position: fixed;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.5rem;
  color: var(--accent);
  background: color-mix(in srgb, var(--bg) 70%, transparent);
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.2s;
  z-index: 999;
}

/* ── Waybar ─────────────────────────────────────────────── */
.waybar {
  position: sticky;
  top: 0;
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 1.25rem;
  height: 36px;
  background: color-mix(in srgb, var(--surface) 80%, transparent);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border-bottom: 1px solid color-mix(in srgb, var(--overlay) 60%, transparent);
  font-size: 0.75rem;
}

.wb-left, .wb-right {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.wb-title {
  font-weight: 600;
  color: var(--text);
  letter-spacing: 0.05em;
  font-size: 0.8rem;
}

.status-dot {
  width: 7px; height: 7px;
  border-radius: 50%;
  background: var(--muted);
}
.status-dot.ok  { background: var(--green); }
.status-dot.err { background: var(--red); }

.clock {
  color: var(--text-dim);
  font-size: 0.75rem;
  min-width: 44px;
  text-align: right;
}

.icon-btn {
  background: none;
  border: none;
  color: var(--text-dim);
  cursor: pointer;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 0.85rem;
  transition: color 0.15s, background 0.15s;
}
.icon-btn:hover { color: var(--text); background: var(--overlay); }

/* ── Layout ─────────────────────────────────────────────── */
main.layout {
  position: relative;
  z-index: 1;
  display: grid;
  grid-template-columns: 320px 1fr;
  gap: 0.75rem;
  padding: 0.75rem;
  flex: 1;
  align-items: start;
}


@media (max-width: 900px) {
  main.layout { grid-template-columns: 1fr; }
}

@media (max-width: 768px) {
  .waybar        { padding: 0 0.75rem; }
  main.layout    { padding: 0.5rem; gap: 0.5rem; }
  .table-toolbar { flex-wrap: wrap; gap: 0.4rem; }
  .filter-input  { width: 100%; }
}

.col-left, .col-right {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  min-width: 0;
}

/* ── Glass panel ────────────────────────────────────────── */
.glass-panel {
  background: color-mix(in srgb, var(--surface) 65%, transparent);
  backdrop-filter: blur(var(--wp-blur, 12px));
  -webkit-backdrop-filter: blur(var(--wp-blur, 12px));
  border: 1px solid color-mix(in srgb, var(--overlay) 70%, transparent);
  border-radius: 10px;
  overflow: hidden;
}

.panel-titlebar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0.5rem 0.75rem;
  background: color-mix(in srgb, var(--surface) 80%, transparent);
  border-bottom: 1px solid color-mix(in srgb, var(--overlay) 60%, transparent);
  font-size: 0.7rem;
  color: var(--text-dim);
}

.panel-title {
  flex: 1;
  font-family: ui-monospace, monospace;
  font-size: 0.7rem;
  color: var(--text-dim);
  margin-left: 2px;
}

/* ── Stats panel ────────────────────────────────────────── */
.stats-panel .stats-grid {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 0;
}

.stat {
  padding: 1rem 0.75rem;
  text-align: center;
  border-right: 1px solid color-mix(in srgb, var(--overlay) 50%, transparent);
}
.stat:last-child { border-right: none; }

.stat-val {
  font-size: 1.75rem;
  font-weight: 700;
  color: var(--text);
  line-height: 1;
  margin-bottom: 0.3rem;
}
.stat-val.small { font-size: 0.75rem; font-weight: 400; color: var(--text-dim); }

.stat-lbl {
  font-size: 0.65rem;
  color: var(--text-dim);
  text-transform: uppercase;
  letter-spacing: 0.08em;
}

/* ── Protocol breakdown ─────────────────────────────────── */
.proto-breakdown {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  padding: 0.6rem 0.75rem;
  border-top: 1px solid color-mix(in srgb, var(--overlay) 50%, transparent);
}

.proto-count {
  font-weight: 700;
  margin-left: 3px;
}

/* ── Top attackers ──────────────────────────────────────── */
.attackers-list {
  padding: 0.4rem 0;
  font-size: 0.72rem;
  font-family: ui-monospace, monospace;
  max-height: 260px;
  overflow-y: auto;
}

.attacker-row {
  display: grid;
  grid-template-columns: 18px 1fr auto 32px;
  align-items: center;
  gap: 0.4rem;
  padding: 0.35rem 0.75rem;
  border-bottom: 1px solid color-mix(in srgb, var(--overlay) 30%, transparent);
  overflow: hidden;
}
.attacker-row:last-child { border-bottom: none; }
.attacker-row:hover { background: color-mix(in srgb, var(--overlay) 30%, transparent); }

.attacker-rank  { color: var(--muted); font-size: 0.65rem; }
.attacker-ip-block { overflow: hidden; }
.attacker-ip    { color: var(--accent); display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.attacker-loc   { color: var(--text-dim); font-size: 0.6rem; display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.attacker-count { color: var(--red); font-weight: 600; text-align: right; font-size: 0.7rem; }
.tail-empty     { padding: 1rem 0.75rem; color: var(--text-dim); }

/* ── Chart panel ────────────────────────────────────────── */
.range-toggle {
  display: flex;
  gap: 2px;
  margin-left: auto;
}

.range-toggle button {
  padding: 2px 8px;
  font-size: 0.65rem;
  border: 1px solid var(--muted);
  background: none;
  color: var(--text-dim);
  border-radius: 3px;
  cursor: pointer;
  font-family: ui-monospace, monospace;
}
.range-toggle button.active {
  background: color-mix(in srgb, var(--accent) 20%, transparent);
  color: var(--accent);
  border-color: var(--accent);
}

.chart-wrap {
  height: 180px;
  padding: 0.75rem;
}

/* ── Table panel ────────────────────────────────────────── */
.table-toolbar {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-left: auto;
}

.filter-input {
  background: color-mix(in srgb, var(--overlay) 60%, transparent);
  border: 1px solid var(--muted);
  border-radius: 4px;
  color: var(--text);
  font-family: ui-monospace, monospace;
  font-size: 0.72rem;
  padding: 3px 8px;
  outline: none;
  width: 160px;
}
.filter-input:focus { border-color: var(--accent); }
.filter-input::placeholder { color: var(--subtle); }

.table-wrap {
  overflow-x: auto;
  overflow-y: visible;
  max-height: 480px;
  overflow-y: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.75rem;
  overflow: visible;
}

thead th {
  position: sticky;
  top: 0;
  background: color-mix(in srgb, var(--surface) 90%, transparent);
  backdrop-filter: blur(8px);
  text-align: left;
  color: var(--text-dim);
  font-weight: 500;
  padding: 0.5rem 0.75rem;
  border-bottom: 1px solid var(--overlay);
  white-space: nowrap;
  cursor: pointer;
  user-select: none;
}
thead th:hover { color: var(--text); }
thead th:last-child { cursor: default; }

.sort-icon {
  font-size: 0.65rem;
  color: var(--accent);
  margin-left: 2px;
}

td {
  padding: 0.5rem 0.75rem;
  border-bottom: 1px solid color-mix(in srgb, var(--overlay) 40%, transparent);
  color: var(--text);
  vertical-align: top;
}
tr:last-child td { border-bottom: none; }
tr:hover td { background: color-mix(in srgb, var(--overlay) 25%, transparent); }

.mono { font-family: ui-monospace, monospace; font-size: 0.7rem; }
.time { white-space: nowrap; color: var(--text-dim); font-size: 0.7rem; }
.empty { text-align: center; color: var(--text-dim); padding: 2rem; }

.message-cell { max-width: 260px; }

.msg-wrap    { position: relative; cursor: default; }
.msg-truncated {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 240px;
}

.msg-popup {
  display: none;
  position: absolute;
  top: calc(100% + 6px);
  left: 0;
  z-index: 500;
  background: var(--surface);
  border: 1px solid var(--overlay);
  border-radius: 8px;
  padding: 0.75rem;
  min-width: 280px;
  max-width: 420px;
  box-shadow: 0 8px 24px rgba(0,0,0,0.5);
}
.msg-popup::after {
  content: '';
  position: absolute;
  bottom: 100%;
  left: 16px;
  border: 6px solid transparent;
  border-bottom-color: var(--overlay);
}
.msg-wrap:hover .msg-popup { display: block; }

.msg-popup-text {
  font-family: ui-monospace, monospace;
  font-size: 0.72rem;
  color: var(--text);
  word-break: break-all;
  white-space: pre-wrap;
  margin-bottom: 0.5rem;
  line-height: 1.5;
}

/* ── Protocol pills ─────────────────────────────────────── */
.proto-pill {
  font-size: 0.65rem;
  font-family: ui-monospace, monospace;
  padding: 2px 6px;
  border-radius: 3px;
  background: var(--muted);
  color: var(--text-dim);
  text-transform: uppercase;
  white-space: nowrap;
}
.proto-pill.ssh          { background: color-mix(in srgb, var(--green) 20%, transparent); color: var(--green); }
.proto-pill.telnet       { background: color-mix(in srgb, var(--accent2) 20%, transparent); color: var(--accent2); }
.proto-pill.http         { background: color-mix(in srgb, var(--peach) 20%, transparent); color: var(--peach); }
.proto-pill.masscan      { background: color-mix(in srgb, var(--red) 15%, transparent);   color: var(--red); }
.proto-pill.unknown      { background: transparent; color: var(--muted); border: 1px solid var(--muted); }

/* ── Keycap buttons ─────────────────────────────────────── */
.keycap {
  background: color-mix(in srgb, var(--overlay) 80%, transparent);
  color: var(--text);
  border: 1px solid var(--subtle);
  border-bottom: 3px solid var(--muted);
  border-radius: 5px;
  padding: 0.35rem 0.85rem;
  font-family: ui-monospace, monospace;
  font-size: 0.75rem;
  cursor: pointer;
  transition: transform 0.08s, border-bottom-width 0.08s, background 0.15s;
}
.keycap:hover { background: var(--overlay); border-bottom-color: var(--subtle); }
.keycap:active { transform: translateY(2px); border-bottom-width: 1px; }
.keycap:disabled { opacity: 0.4; cursor: not-allowed; transform: none; }
.keycap.small { padding: 0.2rem 0.5rem; font-size: 0.65rem; }
.keycap.active { background: color-mix(in srgb, var(--accent) 25%, transparent); border-color: var(--accent); color: var(--accent); }
.keycap.danger { color: var(--red); border-color: var(--red); }
.keycap.danger:hover { background: color-mix(in srgb, var(--red) 15%, transparent); }

.btn-delete {
  background: none;
  border: 1px solid var(--muted);
  color: var(--text-dim);
  border-radius: 3px;
  padding: 2px 6px;
  font-size: 0.65rem;
  cursor: pointer;
}
.btn-delete:hover { color: var(--red); border-color: var(--red); }

/* ── Settings ───────────────────────────────────────────── */
.settings-overlay {
  position: fixed;
  inset: 0;
  z-index: 200;
  display: flex;
  align-items: flex-start;
  justify-content: flex-end;
  padding: 0.5rem;
}

.settings-panel {
  width: 340px;
  max-height: calc(100vh - 50px);
  overflow-y: auto;
}

.settings-panel section {
  padding: 1rem 0.75rem;
  border-bottom: 1px solid color-mix(in srgb, var(--overlay) 60%, transparent);
}
.settings-panel section:last-child { border-bottom: none; }

.settings-panel h3 {
  font-size: 0.65rem;
  color: var(--text-dim);
  text-transform: uppercase;
  letter-spacing: 0.1em;
  margin-bottom: 0.75rem;
}

.theme-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.4rem;
}

.theme-btn { width: 100%; text-align: center; }

.wp-actions {
  display: flex;
  gap: 0.4rem;
  margin-bottom: 0.5rem;
}

.hint {
  font-size: 0.65rem;
  color: var(--subtle);
  margin-bottom: 0.75rem;
}

.slider-label {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  font-size: 0.72rem;
  color: var(--text-dim);
  margin-bottom: 0.6rem;
}

input[type="range"] {
  width: 100%;
  accent-color: var(--accent);
}

.danger-actions {
  display: flex;
  gap: 0.4rem;
  margin-top: 0.5rem;
}

/* ── Mobile cards ───────────────────────────────────────── */
.mobile-cards {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.attempt-card {
  padding: 0.65rem 0.75rem;
  border-bottom: 1px solid color-mix(in srgb, var(--overlay) 40%, transparent);
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
}
.attempt-card:last-child { border-bottom: none; }

.card-header {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.card-ip {
  flex: 1;
  color: var(--accent);
  font-size: 0.8rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-meta {
  display: flex;
  justify-content: space-between;
  font-size: 0.68rem;
  color: var(--text-dim);
}

.card-time { color: var(--muted); }

.card-message {
  font-size: 0.68rem;
  color: var(--text-dim);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* ── Misc ───────────────────────────────────────────────── */
.centered {
  position: relative;
  z-index: 1;
  text-align: center;
  padding: 4rem;
  color: var(--text-dim);
}
.err-text { color: var(--red); }

/* ── Settings transition ────────────────────────────────── */
.settings-enter-active,
.settings-leave-active { transition: opacity 0.15s, transform 0.15s; }
.settings-enter-from,
.settings-leave-to { opacity: 0; transform: translateY(-8px) scale(0.97); }
</style>
