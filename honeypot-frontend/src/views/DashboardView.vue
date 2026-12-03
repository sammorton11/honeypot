<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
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

const router = useRouter()
const auth = useAuthStore()

const attempts = ref<Attempt[]>([])
const loading = ref(false)
const error = ref('')

const authHeaders = computed(() => ({ 'X-API-KEY': auth.apiKey }))

async function fetchAttempts() {
    loading.value = true
    error.value = ''
    try {
        const res = await fetch('/api/attempts', { headers: authHeaders.value })
        if (res.status === 401) {
            auth.logout()
            router.push('/login')
            return
        }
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
    if (!confirm('Delete all attempts? This cannot be undone.')) return
    await fetch('/api/attempts', { method: 'DELETE', headers: authHeaders.value })
    attempts.value = []
}

async function copy(text: string) {
    await navigator.clipboard.writeText(text)
}

function exportCSV() {
    const headers = ['ID', 'IP', 'Protocol', 'Country', 'City', 'Message', 'Time']
    const rows = attempts.value.map((a) =>
        [a.id, a.address, a.protocol, a.country || '', a.city || '', a.message || '',
            new Date(a.created_at).toISOString()]
        .map((f) => `"${String(f).replace(/"/g, '""')}"`)
        .join(',')
    )
    const csv = [headers.join(','), ...rows].join('\n')
    const blob = new Blob([csv], { type: 'text/csv' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `honeytrap-${new Date().toISOString().slice(0, 10)}.csv`
    a.click()
    URL.revokeObjectURL(url)
}

function logout() {
    auth.logout()
    router.push('/login')
}

const totalAttempts = computed(() => attempts.value.length)

const uniqueIPs = computed(
    () => new Set(attempts.value.map((a) => a.address.split(':')[0])).size,
)

const topCountry = computed(() => {
    const counts: Record<string, number> = {}
    for (const a of attempts.value) {
        if (a.country) counts[a.country] = (counts[a.country] ?? 0) + 1
    }
    const sorted = Object.entries(counts).sort((x, y) => y[1] - x[1])
    return sorted[0]?.[0] ?? '—'
})

const lastSeen = computed(() => {
    const latest = attempts.value[0]
    if (!latest) return '—'
    return new Date(latest.created_at).toLocaleString()
})

const chartData = computed(() => {
    const now = new Date()
    const labels: string[] = []
    const data: number[] = []

    for (let i = 23; i >= 0; i--) {
        const slot = new Date(now)
        slot.setHours(slot.getHours() - i, 0, 0, 0)
        labels.push(slot.getHours().toString().padStart(2, '0') + ':00')
        const count = attempts.value.filter((a) => {
            const d = new Date(a.created_at)
            return (
                d.getFullYear() === slot.getFullYear() &&
                d.getMonth() === slot.getMonth() &&
                d.getDate() === slot.getDate() &&
                d.getHours() === slot.getHours()
            )
        }).length
        data.push(count)
    }

    return {
        labels,
        datasets: [
            {
                label: 'Attacks',
                data,
                backgroundColor: '#238636',
                borderRadius: 4,
            },
        ],
    }
})

const chartOptions = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
        legend: { display: false },
    },
    scales: {
        x: {
            ticks: { color: '#8b949e', font: { size: 10 } },
            grid: { color: '#21262d' },
        },
        y: {
            ticks: { color: '#8b949e' },
            grid: { color: '#21262d' },
            beginAtZero: true,
        },
    },
} as const

onMounted(fetchAttempts)
</script>

<template>
    <div class="dashboard">
        <header>
            <h1>HoneyTrap</h1>
            <div class="header-actions">
                <button class="btn-secondary" @click="exportCSV" :disabled="!attempts.length">Export CSV</button>
                <button class="btn-danger" @click="deleteAll">Clear All</button>
                <button class="btn-secondary" @click="logout">Logout</button>
            </div>
        </header>

        <div v-if="loading" class="centered">Loading...</div>
        <div v-else-if="error" class="centered error">{{ error }}</div>

        <template v-else>
            <div class="stats-grid">
                <div class="stat-card">
                    <div class="stat-value">{{ totalAttempts }}</div>
                    <div class="stat-label">Total Attacks</div>
                </div>
                <div class="stat-card">
                    <div class="stat-value">{{ uniqueIPs }}</div>
                    <div class="stat-label">Unique IPs</div>
                </div>
                <div class="stat-card">
                    <div class="stat-value">{{ topCountry }}</div>
                    <div class="stat-label">Top Country</div>
                </div>
                <div class="stat-card">
                    <div class="stat-value small">{{ lastSeen }}</div>
                    <div class="stat-label">Last Seen</div>
                </div>
            </div>

            <div class="panel chart-panel">
                <h2>Attacks — Last 24 Hours</h2>
                <div class="chart-wrap">
                    <Bar :data="chartData" :options="chartOptions" />
                </div>
            </div>

            <div class="panel">
                <h2>Recent Attempts</h2>
                <div class="table-wrap">
                    <table>
                        <thead>
                            <tr>
                                <th>IP</th>
                                <th>Protocol</th>
                                <th>Country</th>
                                <th>City</th>
                                <th>Message</th>
                                <th>Time</th>
                                <th></th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr v-for="a in attempts" :key="a.id">
                                <td class="mono">{{ a.address }}</td>
                                <td><span class="protocol-badge" :class="a.protocol">{{ a.protocol || '—' }}</span></td>
                                <td>{{ a.country || '—' }}</td>
                                <td>{{ a.city || '—' }}</td>
                                <td class="mono message">
                                    <span class="msg-wrap">
                                        <span class="msg-truncated">{{ a.message || '—' }}</span>
                                        <div v-if="a.message" class="msg-popup">
                                            <div class="msg-popup-text">{{ a.message }}</div>
                                            <button class="msg-copy" @click.stop="copy(a.message)">Copy</button>
                                        </div>
                                    </span>
                                </td>
                                <td class="time">{{ new Date(a.created_at).toLocaleString() }}</td>
                                <td>
                                    <button class="btn-delete" @click="deleteAttempt(a.id)" title="Delete">✕</button>
                                </td>
                            </tr>
                            <tr v-if="!attempts.length">
                                <td colspan="6" class="empty">No attempts recorded yet.</td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </div>
        </template>
    </div>
</template>

<style scoped>
.dashboard {
    min-height: 100%;
    padding: 1.5rem 2rem;
    width: 100%;
}

header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 1.5rem;
    padding-bottom: 1rem;
    border-bottom: 1px solid #21262d;
}

h1 {
    margin: 0;
    font-size: 1.5rem;
    color: #f0f6fc;
}

h2 {
    font-size: 0.875rem;
    color: #8b949e;
    margin: 0 0 1rem;
    text-transform: uppercase;
    letter-spacing: 0.05em;
}

.header-actions {
    display: flex;
    gap: 0.5rem;
}

button {
    padding: 0.5rem 1rem;
    border: none;
    border-radius: 6px;
    font-size: 0.8rem;
    cursor: pointer;
    transition: opacity 0.15s;
}

button:hover {
    opacity: 0.85;
}

.btn-secondary {
    background: #21262d;
    color: #f0f6fc;
    border: 1px solid #30363d;
}

.btn-danger {
    background: #da3633;
    color: #fff;
}

.btn-delete {
    background: none;
    color: #6e7681;
    padding: 0.25rem 0.5rem;
    font-size: 0.75rem;
    border: 1px solid #30363d;
    border-radius: 4px;
}

.btn-delete:hover {
    color: #f85149;
    border-color: #f85149;
    opacity: 1;
}

.stats-grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 1rem;
    margin-bottom: 1.5rem;
}

@media (max-width: 768px) {
    .stats-grid {
        grid-template-columns: repeat(2, 1fr);
    }
}

.stat-card {
    background: #161b22;
    border: 1px solid #30363d;
    border-radius: 8px;
    padding: 1.25rem;
    text-align: center;
}

.stat-value {
    font-size: 2rem;
    font-weight: 700;
    color: #f0f6fc;
    line-height: 1;
    margin-bottom: 0.4rem;
}

.stat-value.small {
    font-size: 1rem;
    font-weight: 400;
}

.stat-label {
    font-size: 0.75rem;
    color: #8b949e;
    text-transform: uppercase;
    letter-spacing: 0.05em;
}

.panel {
    background: #161b22;
    border: 1px solid #30363d;
    border-radius: 8px;
    padding: 1.25rem;
    margin-bottom: 1.5rem;
}

.chart-panel .chart-wrap {
    height: 220px;
}

.table-wrap {
    overflow-x: auto;
    overflow-y: visible;
}

table {
    overflow: visible;
}

table {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.8rem;
}

th {
    text-align: left;
    color: #8b949e;
    font-weight: 500;
    padding: 0.5rem 0.75rem;
    border-bottom: 1px solid #21262d;
    white-space: nowrap;
}

td {
    padding: 0.6rem 0.75rem;
    border-bottom: 1px solid #21262d;
    color: #c9d1d9;
    vertical-align: top;
}

tr:last-child td {
    border-bottom: none;
}

tr:hover td {
    background: #1c2128;
}

.mono {
    font-family: ui-monospace, monospace;
    font-size: 0.75rem;
}

.message {
    max-width: 280px;
}

.msg-truncated {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.msg-wrap {
    position: relative;
    cursor: default;
}

.msg-popup {
    display: none;
    position: absolute;
    top: calc(100% + 8px);
    left: 0;
    z-index: 1000;
    background: #161b22;
    border: 1px solid #30363d;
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
    border-bottom-color: #30363d;
}

.msg-wrap:hover .msg-popup {
    display: block;
}

.msg-popup-text {
    font-family: ui-monospace, monospace;
    font-size: 0.75rem;
    color: #c9d1d9;
    word-break: break-all;
    white-space: pre-wrap;
    margin-bottom: 0.5rem;
    line-height: 1.5;
}

.msg-copy {
    padding: 0.25rem 0.6rem;
    font-size: 0.7rem;
    background: #21262d;
    color: #8b949e;
    border: 1px solid #30363d;
    border-radius: 4px;
    cursor: pointer;
}

.msg-copy:hover {
    color: #f0f6fc;
    border-color: #58a6ff;
    opacity: 1;
}

.time {
    white-space: nowrap;
    color: #8b949e;
}

.empty {
    text-align: center;
    color: #8b949e;
    padding: 2rem;
}

.centered {
    text-align: center;
    padding: 4rem;
    color: #8b949e;
}

.error {
    color: #f85149;
}

.protocol-badge {
    font-size: 0.7rem;
    font-family: ui-monospace, monospace;
    padding: 0.15rem 0.4rem;
    border-radius: 4px;
    background: #21262d;
    color: #8b949e;
    text-transform: uppercase;
}

.protocol-badge.ssh {
    background: #1f3a2a;
    color: #3fb950;
}

.protocol-badge.telnet {
    background: #2d1f3a;
    color: #bc8cff;
}
</style>
