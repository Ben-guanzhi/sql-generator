import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router'
import Login from '../views/Login.vue'
import index from '../views/index.vue'
import DynamicRender from '../views/DynamicRender.vue'
import { useUserStore } from '../store/modules/user'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: '/index'
  },
  {
    path: '/login',
    name: 'Login',
    component: Login
  },
  {
    path: '/index',
    name: 'index',
    component: index,
    meta: { requiresAuth: true }
  },
  {
    path: '/online-config',
    name: 'onlineConfig',
    component: index,
    meta: { requiresAuth: true }
  },
  {
    path: '/user-management',
    name: 'userManagement',
    component: index,
    meta: { requiresAuth: true }
  },
  {
    path: '/dynamic-render',
    name: 'dynamicRender',
    component: DynamicRender,
    meta: { requiresAuth: true }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from) => {
  const userStore = useUserStore()
  
  // 检查路由是否需要认证
  if (to.matched.some(record => record.meta.requiresAuth)) {
    // 需要认证，检查token
    if (!userStore.token) {
      return '/login'
    }
  }

  // 如果已经在登录页且有token，重定向到首页
  if (to.path === '/login' && userStore.token) {
    return '/'
  }
})

export default router