import { describe, test, expect, beforeEach } from 'vitest'
import { createRouter, createMemoryHistory } from 'vue-router'

// Recreate the guard with memory history so we don't mount real components.
// We're testing the guard logic, not the component tree.
function makeRouter() {
    const router = createRouter({
        history: createMemoryHistory(),
        routes: [
            { path: '/login', component: { template: '<div/>' } },
            { path: '/dashboard', component: { template: '<div/>' }, meta: { requiresAuth: true } },
        ],
    })

    router.beforeEach((to) => {
        const apiKey = localStorage.getItem('apiKey')
        if (to.meta.requiresAuth && !apiKey) return '/login'
        if (to.path === '/login' && apiKey) return '/dashboard'
    })

    return router
}

describe('router auth guard', () => {
    beforeEach(() => localStorage.clear())

    test('unauthenticated user navigating to /dashboard is redirected to /login', async () => {
        const router = makeRouter()
        await router.push('/dashboard')
        expect(router.currentRoute.value.path).toBe('/login')
    })

    test('authenticated user navigating to /login is redirected to /dashboard', async () => {
        localStorage.setItem('apiKey', 'valid-key')
        const router = makeRouter()
        await router.push('/login')
        expect(router.currentRoute.value.path).toBe('/dashboard')
    })

    test('authenticated user can reach /dashboard', async () => {
        localStorage.setItem('apiKey', 'valid-key')
        const router = makeRouter()
        await router.push('/dashboard')
        expect(router.currentRoute.value.path).toBe('/dashboard')
    })
})
