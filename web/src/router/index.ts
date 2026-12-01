import { createRouter, createWebHistory } from 'vue-router'
import DashboardView from '@/views/DashboardView.vue'
import InstanceListView from '@/views/instance/ListView.vue'
import FrpListView from '@/views/frp/ListView.vue'
import ProfileView from '@/views/setting/ProfileView.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      redirect: '/dashboard/base',
    },
    {
      path: '/dashboard',
      redirect: '/dashboard/base',
    },
    {
      path: '/dashboard/base',
      name: 'dashboard-base',
      component: DashboardView,
    },
    {
      path: '/instance',
      redirect: '/instance/list',
    },
    {
      path: '/instance/list',
      name: 'instance-list',
      component: InstanceListView,
    },
    {
      path: '/instance/create',
      name: 'instance-create',
      component: () => import('@/views/instance/CreateView.vue')
    },
    {
      path: '/instance/console/:publicId',
      name: 'instance-console',
      component: () => import('@/views/instance/ConsoleView.vue')
    },
    {
      path: '/frp',
      redirect: '/frp/list',
    },

    {
      path: '/frp/list',
      name: 'frp-list',
      component: FrpListView,
    },
    {
      path: '/setting',
      redirect: '/setting/profile',
    },
    {
      path: '/setting/profile',
      name: 'profile',
      component: ProfileView,
    },
    {
      path: '/about',
      name: 'about',
      component: () => import('@/views/AboutView.vue')
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/dashboard/base',
    },
    {
      path: '/dashboard/:pathMatch(.*)*',
      redirect: '/dashboard/base',
    },
    {
      path: '/instance/:pathMatch(.*)*',
      redirect: '/instance/list',
    },
    {
      path: '/frp/:pathMatch(.*)*',
      redirect: '/frp/list',
    },
  ],
})

export default router
