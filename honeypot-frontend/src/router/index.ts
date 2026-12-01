import { createRouter, createWebHistory } from 'vue-router'
import LoginView from '@/views/LoginView.vue'
import DashboardView from '@/views/DashboardView.vue'

const router = createRouter({
    history: createWebHistory(import.meta.env.BASE_URL),
    routes: [
        { path: '/', redirect: '/dashboard' },
        { path: '/login', component: LoginView },
        { path: '/dashboard', component: DashboardView, meta: { requiresAuth: true } },
    ],
})

router.beforeEach((to) => {
    const apiKey = localStorage.getItem('apiKey')
    if (to.meta.requiresAuth && !apiKey) return '/login'
    if (to.path === '/login' && apiKey) return '/dashboard'
})

export default router
