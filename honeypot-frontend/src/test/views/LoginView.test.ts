import { describe, test, expect, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import { http, HttpResponse } from 'msw'
import { server } from '../mocks/server'
import LoginView from '@/views/LoginView.vue'

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/login', component: LoginView },
      { path: '/dashboard', component: { template: '<div/>' } },
    ],
  })
}

async function mountLogin() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = makeRouter()
  await router.push('/login')
  const wrapper = mount(LoginView, {
    global: { plugins: [pinia, router] },
  })
  return { wrapper, router }
}

describe('LoginView', () => {
  beforeEach(() => localStorage.clear())

  test('submitting an empty field shows validation error without hitting the API', async () => {
    // onUnhandledRequest: 'error' in setup.ts means any unexpected fetch would throw —
    // so if this test passes, we know no fetch was made.
    const { wrapper } = await mountLogin()
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('API key is required')
  })

  test('non-401 error shows server error message', async () => {
    server.use(
      http.get('/api/attempts', () => new HttpResponse(null, { status: 502 })),
    )
    const { wrapper } = await mountLogin()
    await wrapper.find('input').setValue('some-key')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('Server error (502)')
  })

  test('401 response shows "Invalid API key"', async () => {
    server.use(
      http.get('/api/attempts', () => new HttpResponse(null, { status: 401 })),
    )
    const { wrapper } = await mountLogin()
    await wrapper.find('input').setValue('wrong-key')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('Invalid API key')
  })

  test('200 response stores key in localStorage and navigates to /dashboard', async () => {
    // default MSW handler returns 200 for GET /api/attempts
    const { wrapper, router } = await mountLogin()
    await wrapper.find('input').setValue('correct-key')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(localStorage.getItem('apiKey')).toBe('correct-key')
    expect(router.currentRoute.value.path).toBe('/dashboard')
  })

  test('network failure shows "Connection failed"', async () => {
    server.use(
      http.get('/api/attempts', () => HttpResponse.error()),
    )
    const { wrapper } = await mountLogin()
    await wrapper.find('input').setValue('some-key')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('Connection failed')
  })
})
