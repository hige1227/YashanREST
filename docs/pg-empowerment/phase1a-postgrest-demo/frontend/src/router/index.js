import { createRouter, createWebHistory } from 'vue-router'
import i18n from '../locales'

const routes = [
  { path: '/', redirect: '/dashboard' },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('../views/SalesDashboard.vue'),
    meta: { title: 'nav.dashboard', icon: 'DataAnalysis' },
  },
  {
    path: '/orders',
    name: 'OrderList',
    component: () => import('../views/OrderList.vue'),
    meta: { title: 'nav.orders', icon: 'List' },
  },
  {
    path: '/orders/:id',
    name: 'OrderDetail',
    component: () => import('../views/OrderDetail.vue'),
    meta: { title: 'nav.orderDetail', hidden: true },
  },
  {
    path: '/products',
    name: 'ProductQuery',
    component: () => import('../views/ProductQuery.vue'),
    meta: { title: 'nav.products', icon: 'Goods' },
  },
  {
    path: '/about',
    name: 'About',
    component: () => import('../views/About.vue'),
    meta: { title: 'nav.about', icon: 'InfoFilled' },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to) => {
  const t = i18n.global.t
  document.title = `${t(to.meta.title || '')} - ${t('app.platformTitle')}`
})

export default router
