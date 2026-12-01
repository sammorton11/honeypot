import { describe, test, expect, beforeEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import { http, HttpResponse } from 'msw'
import { server } from '../mocks/server'
import { mockAttempts } from '../mocks/handlers'
import { useAuthStore } from '@/stores/auth'
import DashboardView from '@/views/DashboardView.vue'

// chart.js uses <canvas> which JSDOM doesn't implement.
// Mock vue-chartjs so the Bar component renders a stub instead of
// trying to get a 2D canvas context (which would throw).
vi.mock('vue-chartjs', () => ({
  Bar: { template: '<canvas data-testid="chart" />' },
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/login', component: { template: '<div/>' } },
      { path: '/dashboard', component: DashboardView },
    ],
  })
}

async function mountDashboard() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const auth = useAuthStore()
  auth.login('test-key')
  const router = makeRouter()
  await router.push('/dashboard')
  const wrapper = mount(DashboardView, {
    global: { plugins: [pinia, router] },
  })
  await flushPromises()
  return { wrapper, router, auth }
}

describe('DashboardView', () => {
  beforeEach(() => localStorage.clear())

  test('renders total attack count from API data', async () => {
    const { wrapper } = await mountDashboard()
    // mockAttempts has 3 entries
    expect(wrapper.text()).toContain('3')
    expect(wrapper.text()).toContain('Total Attacks')
  })

  test('unique IPs deduplicates by host (strips port)', async () => {
    // mockAttempts: 1.2.3.4:54321, 1.2.3.4:54322, 5.6.7.8:12345
    // unique hosts: 1.2.3.4 and 5.6.7.8 = 2
    const { wrapper } = await mountDashboard()
    expect(wrapper.text()).toContain('2')
    expect(wrapper.text()).toContain('Unique IPs')
  })

  test('top country shows the most frequent country', async () => {
    // China appears twice, US once → China wins
    const { wrapper } = await mountDashboard()
    expect(wrapper.text()).toContain('China')
    expect(wrapper.text()).toContain('Top Country')
  })

  test('clicking delete removes that row from the table', async () => {
    const { wrapper } = await mountDashboard()
    const rowsBefore = wrapper.findAll('tbody tr').length
    await wrapper.find('.btn-delete').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('tbody tr').length).toBe(rowsBefore - 1)
  })

  test('401 response triggers logout and redirects to /login', async () => {
    server.use(
      http.get('/api/attempts', () => new HttpResponse(null, { status: 401 })),
    )
    const { router, auth } = await mountDashboard()
    await flushPromises()
    expect(auth.apiKey).toBe('')
    expect(localStorage.getItem('apiKey')).toBeNull()
    expect(router.currentRoute.value.path).toBe('/login')
  })

  test('empty attempts list shows the empty state message', async () => {
    server.use(
      http.get('/api/attempts', () => HttpResponse.json([])),
    )
    const { wrapper } = await mountDashboard()
    expect(wrapper.text()).toContain('No attempts recorded yet')
  })
})
