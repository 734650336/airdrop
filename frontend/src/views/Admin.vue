<template>
  <div class="container admin-page">
    <div v-if="!token" class="card login-card">
      <h1>管理后台登录</h1>
      <form @submit.prevent="handleLogin" class="login-form">
        <div class="form-group">
          <label>用户名</label>
          <input v-model="username" type="text" required placeholder="admin" />
        </div>
        <div class="form-group">
          <label>密码</label>
          <input v-model="password" type="password" required placeholder="密码" />
        </div>
        <p class="error-msg" v-if="loginError">{{ loginError }}</p>
        <button type="submit" class="btn-primary" :disabled="logging">登录</button>
      </form>
    </div>

    <template v-else>
      <div class="admin-header">
        <h1>CBW 空投管理</h1>
        <button class="btn-secondary" @click="logout">退出</button>
      </div>

      <!-- 活动列表 -->
      <div class="card">
        <h2>活动列表</h2>
        <button class="btn-primary btn-sm" @click="showCreateCampaign = true" style="margin-bottom: 16px">
          新建活动
        </button>
        <div v-if="campaignsLoading" class="text-muted">加载中...</div>
        <div v-else class="table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>名称</th>
                <th>每人每天</th>
                <th>总量</th>
                <th>开始/结束</th>
                <th>状态</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="c in campaigns" :key="c.id">
                <td>{{ c.id }}</td>
                <td>{{ c.name }}</td>
                <td>{{ c.token_amount }} CBW</td>
                <td>{{ c.total_supply != null ? c.total_supply.toLocaleString() : '-' }}</td>
                <td>{{ formatDate(c.start_at) }} ~ {{ formatDate(c.end_at) }}</td>
                <td>{{ c.active ? '开启' : '关闭' }}</td>
                <td>
                  <button class="btn-sm btn-secondary" @click="openCampaignDetail(c)">白名单/记录</button>
                  <button class="btn-sm" style="background: var(--error); color: white" @click="doDeleteCampaign(c.id)">删除</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- 新建活动弹窗 -->
      <div v-if="showCreateCampaign" class="modal" @click.self="showCreateCampaign = false">
        <div class="modal-content card">
          <h2>新建活动</h2>
          <form @submit.prevent="createCampaign">
            <div class="form-group">
              <label>名称</label>
              <input v-model="newCampaign.name" required placeholder="活动名称" />
            </div>
            <div class="form-group">
              <label>描述</label>
              <input v-model="newCampaign.description" placeholder="描述" />
            </div>
            <div class="form-group">
              <label>发放总量 (CBW)</label>
              <input v-model.number="newCampaign.total_supply" type="number" required placeholder="10000000" />
            </div>
            <div class="form-group">
              <label>每人每天可领 (CBW)</label>
              <input v-model="newCampaign.token_amount" required placeholder="10" />
            </div>
            <div class="form-group">
              <label>开始时间</label>
              <input v-model="newCampaign.start_at" type="datetime-local" required />
            </div>
            <div class="form-group">
              <label>结束时间</label>
              <input v-model="newCampaign.end_at" type="datetime-local" required />
            </div>
            <p class="error-msg" v-if="createError">{{ createError }}</p>
            <div class="modal-actions">
              <button type="button" class="btn-secondary" @click="showCreateCampaign = false">取消</button>
              <button type="submit" class="btn-primary">创建</button>
            </div>
          </form>
        </div>
      </div>

      <!-- 活动详情：白名单 + 领取记录 -->
      <div v-if="detailCampaign" class="modal" @click.self="detailCampaign = null">
        <div class="modal-content card detail-modal">
          <h2>{{ detailCampaign.name }} - 白名单与领取</h2>
          <button class="btn-secondary btn-sm" @click="detailCampaign = null" style="position: absolute; top: 24px; right: 24px">关闭</button>

          <div class="tabs">
            <button :class="{ active: detailTab === 'whitelist' }" @click="detailTab = 'whitelist'">白名单</button>
            <button :class="{ active: detailTab === 'claims' }" @click="detailTab = 'claims'">领取记录</button>
          </div>

          <div v-if="detailTab === 'whitelist'" class="tab-panel">
            <div class="form-inline">
              <input v-model="wlAddress" placeholder="钱包地址" style="flex:1; max-width: 320px" />
              <input v-model="wlAmount" placeholder="数量" style="width: 100px" />
              <button class="btn-primary btn-sm" @click="addOneWhitelist">添加</button>
            </div>
            <p class="text-muted" style="margin: 8px 0">或批量添加（每行：地址,数量）</p>
            <textarea v-model="bulkWlText" placeholder="0x123...,100&#10;0x456...,200" rows="4" style="width:100%; margin-bottom:8px; border-radius:8px; padding:12px; background: var(--bg); border: 1px solid var(--border); color: var(--text)"></textarea>
            <button class="btn-secondary btn-sm" @click="bulkAddWhitelist">批量添加</button>
            <div class="table-wrap" style="margin-top: 16px">
              <table class="data-table">
                <thead>
                  <tr>
                    <th>地址</th>
                    <th>数量</th>
                    <th>操作</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="w in whitelist" :key="w.address">
                    <td class="mono">{{ shortAddr(w.address) }}</td>
                    <td>{{ w.amount }}</td>
                    <td><button class="btn-sm" style="color: var(--error)" @click="removeWl(w.address)">移除</button></td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p v-if="whitelist.length === 0" class="text-muted">暂无白名单</p>
          </div>

          <div v-if="detailTab === 'claims'" class="tab-panel">
            <div class="table-wrap">
              <table class="data-table">
                <thead>
                  <tr>
                    <th>地址</th>
                    <th>数量</th>
                    <th>领取时间</th>
                    <th>TxHash</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="cl in detailClaims" :key="cl.id">
                    <td class="mono">{{ shortAddr(cl.address) }}</td>
                    <td>{{ cl.amount }}</td>
                    <td>{{ formatDate(cl.claimed_at) }}</td>
                    <td class="mono">{{ cl.tx_hash || '-' }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p v-if="detailClaims.length === 0" class="text-muted">暂无领取记录</p>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue'
import * as api from '../api'

const token = ref(localStorage.getItem('admin_token') || '')
const username = ref('')
const password = ref('')
const loginError = ref('')
const logging = ref(false)

const campaigns = ref([])
const campaignsLoading = ref(false)
const showCreateCampaign = ref(false)
const newCampaign = ref({
  name: '',
  description: '',
  total_supply: 10000000,
  token_amount: '10',
  start_at: '',
  end_at: '',
})
const createError = ref('')

const detailCampaign = ref(null)
const detailTab = ref('whitelist')
const whitelist = ref([])
const detailClaims = ref([])
const wlAddress = ref('')
const wlAmount = ref('')
const bulkWlText = ref('')

function formatDate(iso) {
  if (!iso) return '-'
  return new Date(iso).toLocaleString('zh-CN')
}

function shortAddr(addr) {
  if (!addr) return ''
  return addr.slice(0, 8) + '...' + addr.slice(-6)
}

async function handleLogin() {
  loginError.value = ''
  logging.value = true
  try {
    const res = await api.adminLogin(username.value, password.value)
    token.value = res.token
    localStorage.setItem('admin_token', res.token)
  } catch (e) {
    loginError.value = e.message
  } finally {
    logging.value = false
  }
}

function logout() {
  token.value = ''
  localStorage.removeItem('admin_token')
}

async function loadCampaigns() {
  campaignsLoading.value = true
  try {
    campaigns.value = await api.getCampaigns()
  } catch (e) {
    console.error(e)
  } finally {
    campaignsLoading.value = false
  }
}

async function createCampaign() {
  createError.value = ''
  // datetime-local 为本地时间，用 Date 解析后再转 UTC 存储
  const s = newCampaign.value.start_at
  const e = newCampaign.value.end_at
  try {
    await api.createCampaign({
      name: newCampaign.value.name,
      description: newCampaign.value.description,
      total_supply: Number(newCampaign.value.total_supply) || 10000000,
      token_amount: newCampaign.value.token_amount || '10',
      start_at: new Date(s).toISOString(),
      end_at: new Date(e).toISOString(),
    })
    showCreateCampaign.value = false
    newCampaign.value = { name: '', description: '', total_supply: 10000000, token_amount: '10', start_at: '', end_at: '' }
    loadCampaigns()
  } catch (err) {
    createError.value = err.message
  }
}

async function doDeleteCampaign(id) {
  if (!confirm('确定删除该活动？')) return
  try {
    await api.deleteCampaign(id)
    loadCampaigns()
    if (detailCampaign.value?.id === id) detailCampaign.value = null
  } catch (e) {
    alert(e.message)
  }
}

async function openCampaignDetail(c) {
  detailCampaign.value = c
  detailTab.value = 'whitelist'
  loadWhitelist()
  loadDetailClaims()
}

function loadWhitelist() {
  if (!detailCampaign.value) return
  api.getWhitelist(detailCampaign.value.id).then((list) => (whitelist.value = list)).catch(console.error)
}

function loadDetailClaims() {
  if (!detailCampaign.value) return
  api.getClaims(detailCampaign.value.id).then((list) => (detailClaims.value = list)).catch(console.error)
}

watch(detailCampaign, () => {
  if (detailCampaign.value) {
    loadWhitelist()
    loadDetailClaims()
  }
})

async function addOneWhitelist() {
  if (!detailCampaign.value || !wlAddress.value.trim() || !wlAmount.value.trim()) return
  try {
    await api.addWhitelist(detailCampaign.value.id, wlAddress.value.trim(), wlAmount.value.trim())
    wlAddress.value = ''
    wlAmount.value = ''
    loadWhitelist()
  } catch (e) {
    alert(e.message)
  }
}

async function bulkAddWhitelist() {
  if (!detailCampaign.value || !bulkWlText.value.trim()) return
  const lines = bulkWlText.value.trim().split('\n').filter((l) => l.trim())
  const entries = lines.map((line) => {
    const [address, amount] = line.split(/[,，]/).map((s) => s.trim())
    return { address: address || '', amount: amount || '0' }
  }).filter((e) => e.address)
  if (entries.length === 0) return
  try {
    await api.bulkAddWhitelist(detailCampaign.value.id, entries)
    bulkWlText.value = ''
    loadWhitelist()
  } catch (e) {
    alert(e.message)
  }
}

async function removeWl(addr) {
  if (!detailCampaign.value || !confirm('移除该地址？')) return
  try {
    await api.removeWhitelist(detailCampaign.value.id, addr)
    loadWhitelist()
  } catch (e) {
    alert(e.message)
  }
}

onMounted(() => {
  if (token.value) loadCampaigns()
})
</script>

<style scoped>
.admin-page {
  max-width: 960px;
}
.login-card {
  max-width: 400px;
  margin: 0 auto;
}
.login-form .form-group {
  margin-bottom: 16px;
}
.login-form label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
}
.login-form input {
  width: 100%;
}
.login-form button {
  margin-top: 8px;
  width: 100%;
}
.admin-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}
.admin-header h1 {
  font-size: 1.5rem;
}
.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.9rem;
}
.data-table th,
.data-table td {
  padding: 10px 12px;
  text-align: left;
  border-bottom: 1px solid var(--border);
}
.data-table th {
  color: var(--muted);
  font-weight: 600;
}
.table-wrap {
  overflow-x: auto;
}
.modal {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
  padding: 20px;
}
.modal-content {
  max-width: 90vw;
  max-height: 90vh;
  overflow: auto;
  position: relative;
}
.detail-modal {
  min-width: 520px;
}
.form-inline {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}
.tabs {
  display: flex;
  gap: 8px;
  margin: 16px 0;
}
.tabs button {
  padding: 8px 16px;
  background: var(--border);
  color: var(--text);
  border-radius: 8px;
}
.tabs button.active {
  background: var(--accent);
  color: white;
}
.tab-panel {
  margin-top: 8px;
}
.mono {
  font-family: monospace;
  font-size: 0.85rem;
}
.modal-actions {
  display: flex;
  gap: 12px;
  margin-top: 16px;
}
</style>
