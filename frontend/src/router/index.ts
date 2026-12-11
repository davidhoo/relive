import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'
import MainLayout from '@/layouts/MainLayout.vue'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login/index.vue'),
    meta: { public: true, title: '登录' }
  },
  {
    path: '/change-Password',
    name: 'ChangePassword',
    component: () => import('@/views/ChangePassword/index.vue'),
    meta: { title: '修改密码' }
  },
  {
    path: '/',
    component: MainLayout,
    redirect: '/dashboard',
    children: [
      { path: 'dashboard', name: 'Dashboard', component: () => import('@/views/Dashboard/index.vue'), meta: { title: '仪表盘', icon: 'DataLine', group: 'content', groupTitle: '内容与记忆' } },
      { path: 'photos', name: 'Photos', component: () => import('@/views/Photos/index.vue'), meta: { title: '照片管理', icon: 'Picture', group: 'content', groupTitle: '内容与记忆' } },
      { path: 'photos/:id', name: 'PhotoDetail', component: () => import('@/views/Photos/Detail.vue'), meta: { title: '照片详情', hidden: true } },
      { path: 'people', name: 'People', component: () => import('@/views/People/index.vue'), meta: { title: '人物管理', icon: 'User', group: 'content', groupTitle: '内容与记忆' } },
      { path: 'people/:id', name: 'PeopleDetail', component: () => import('@/views/People/Detail.vue'), meta: { title: '人物详情', hidden: true } },
      { path: 'events', name: 'Events', component: () => import('@/views/Events/index.vue'), meta: { title: '事件浏览', icon: 'Collection', group: 'content', groupTitle: '内容与记忆' } },
      { path: 'events/:id', name: 'EventDetail', component: () => import('@/views/Events/Detail.vue'), meta: { title: '事件详情', hidden: true } },

      { path: 'display', name: 'Display', component: () => import('@/views/Display/index.vue'), meta: { title: '展示策略', icon: 'View', group: 'display', groupTitle: '展示与设备' } },
      { path: 'devices', name: 'Devices', component: () => import('@/views/Devices/index.vue'), meta: { title: '设备管理', icon: 'Monitor', group: 'display', groupTitle: '展示与设备' } },

      { path: 'tasks', name: 'Tasks', component: () => import('@/views/Tasks/index.vue'), meta: { title: '任务中心', icon: 'Cpu', group: 'system', groupTitle: '任务与系统' } },
      { path: 'config', name: 'Config', component: () => import('@/views/Config/index.vue'), meta: { title: '配置与系统', icon: 'Setting', group: 'system', groupTitle: '任务与系统' } },

      // 兼容旧路径重定向，避免书签或外部链接失效
      { path: 'analysis', redirect: () => ({ path: '/tasks', query: { tab: 'ai' } }), meta: { hidden: true } },
      { path: 'thumbnails', redirect: () => ({ path: '/tasks', query: { tab: 'thumbnails' } }), meta: { hidden: true } },
      { path: 'geocode', redirect: () => ({ path: '/tasks', query: { tab: 'geocode' } }), meta: { hidden: true } },
      { path: 'system', redirect: () => ({ path: '/config', query: { tab: 'danger' } }), meta: { hidden: true } },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

// 路由守卫
router.beforeEach(async (to, from, next) => {
  // 设置页面标题
  if (to.meta.title) {
    document.title = `${to.meta.title} - Relive`
  }

  const userStore = useUserStore()

  // 公开页面（登录页）直接放行
  if (to.meta.public) {
    // 如果已登录且不是首次登录，跳转到首页
    if (userStore.isLoggedIn && !userStore.isFirstLogin) {
      next('/')
      return
    }
    next()
    return
  }

  // 检查是否有 token
  if (!userStore.isLoggedIn) {
    // 没有 token，尝试从服务器获取用户信息（可能有 cookie）
    const userInfo = await userStore.fetchUserInfo()
    if (!userInfo) {
      ElMessage.warning('请先登录')
      next('/login')
      return
    }
  } else if (!userStore.userInfo) {
    // 有 token 但没有用户信息，需要从服务器获取（包括 isFirstLogin 状态）
    const userInfo = await userStore.fetchUserInfo()
    if (!userInfo) {
      // token 无效，重新登录
      ElMessage.warning('登录已过期，请重新登录')
      next('/login')
      return
    }
  }

  // 检查是否是首次登录（必须修改密码）
  if (userStore.isFirstLogin && to.path !== '/change-Password') {
    ElMessage.info('首次登录，请先修改密码')
    next('/change-Password')
    return
  }

  next()
})

export default router
