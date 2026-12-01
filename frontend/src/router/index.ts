import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory('/'),
  routes: [
    {
      path: '/auth',
      component: () => import('@/layouts/AuthLayout.vue'),
      children: [
        { path: 'login',    name: 'login',    component: () => import('@/views/auth/LoginView.vue') },
        { path: 'register', name: 'register', component: () => import('@/views/auth/RegisterView.vue') },
        { path: 'forgot-password', name: 'forgot-password', component: () => import('@/views/auth/ForgotPasswordView.vue') },
        { path: 'reset-password',  name: 'reset-password',  component: () => import('@/views/auth/ResetPasswordView.vue') },
      ],
    },
    {
      path: '/',
      component: () => import('@/layouts/AppLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        { path: '',         name: 'dashboard', component: () => import('@/views/HomeView.vue'), meta: { requiresAuth: false } },
        { path: 'modules',  name: 'modules',   component: () => import('@/views/ModulesView.vue'), meta: { requiresAuth: false } },
        { path: 'modules/:id', name: 'module', component: () => import('@/views/ModuleView.vue'), meta: { requiresAuth: false } },
        { path: 'pricing',  name: 'pricing',   component: () => import('@/views/PricingView.vue'), meta: { requiresAuth: false } },
        { path: 'about',    name: 'about',     component: () => import('@/views/AboutView.vue'), meta: { requiresAuth: false } },
        { path: 'literature', name: 'literature', component: () => import('@/views/LiteratureView.vue'), meta: { requiresAuth: false } },
        { path: 'knowledge-hub', name: 'knowledge-hub', component: () => import('@/views/KnowledgeHubView.vue'), meta: { requiresAuth: false } },
        { path: 'knowledge-hub/:id', name: 'knowledge-hub-post', component: () => import('@/views/KnowledgeHubPostView.vue'), meta: { requiresAuth: false } },
        { path: 'terms',    name: 'terms',     component: () => import('@/views/legal/TermsView.vue'), meta: { requiresAuth: false } },
        { path: 'privacy',  name: 'privacy',   component: () => import('@/views/legal/PrivacyView.vue'), meta: { requiresAuth: false } },
        { path: 'cookies',  name: 'cookies',   component: () => import('@/views/legal/CookiesView.vue'), meta: { requiresAuth: false } },
        { path: 'subjects/:id', name: 'subject', component: () => import('@/views/SubjectView.vue') },
        { path: 'ai',       name: 'ai',        component: () => import('@/views/AIInstructorView.vue'), meta: { fullHeight: true } },
        { path: 'exam',     name: 'exam-setup', component: () => import('@/views/ExamSetupView.vue') },
        { path: 'exam/:id', name: 'exam',      component: () => import('@/views/ExamView.vue'), meta: { fullHeight: true } },
        { path: 'results/:id', name: 'results', component: () => import('@/views/ResultsView.vue') },
        { path: 'sessions', name: 'sessions', component: () => import('@/views/OnlineSessionsView.vue') },
        { path: 'settings', name: 'settings', component: () => import('@/views/SettingsView.vue') },
        { path: 'admin',    name: 'admin',    component: () => import('@/views/AdminView.vue'), meta: { requiresAdmin: true } },
      ],
    },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  await auth.ready
  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.meta.requiresAdmin && !auth.user?.is_admin) {
    return { name: 'dashboard' }
  }
  if ((to.name === 'login' || to.name === 'register') && auth.isAuthenticated) {
    return { name: 'dashboard' }
  }
})

export default router
