import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/', name: 'Home', component: () => import('../views/Home.vue'), meta: { title: 'CBW 空投' } },
  { path: '/claim/:id?', name: 'Claim', component: () => import('../views/Claim.vue'), meta: { title: '领取空投' } },
  { path: '/history', name: 'History', component: () => import('../views/History.vue'), meta: { title: '领取记录' } },
  { path: '/admin', name: 'Admin', component: () => import('../views/Admin.vue'), meta: { title: '管理后台' } },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} | CBW Airdrop` : 'CBW Airdrop'
})

export default router
