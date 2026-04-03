import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
  },
  {
    path: '/',
    name: 'Layout',
    component: () => import('@/views/Layout.vue'),
    redirect: '/files',
    meta: { requiresAuth: true },
    children: [
      { path: 'files', name: 'Files', component: () => import('@/views/Files.vue') },
      { path: 'share', name: 'MyShare', component: () => import('@/views/MyShare.vue') },
    ],
  },
  {
    path: '/s/:code',
    name: 'ShareAccess',
    component: () => import('@/views/ShareAccess.vue'),
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')
  if (to.meta.requiresAuth && !token) {
    next('/login')
  } else {
    next()
  }
})

export default router
