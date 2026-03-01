<template>
  <div class="container history-page">
    <div class="history-tip">
      <span class="tip-icon">◇</span>
      <span>此处展示当前连接钱包的全部 CBW 领取记录，按时间倒序排列。</span>
    </div>
    <div class="card history-card">
      <p class="section-label">Claim History</p>
      <h1 class="page-title">领取记录</h1>
      <p class="history-desc">连接钱包后可查看该地址的 CBW 领取记录。</p>

      <div v-if="!isConnected" class="connect-section">
        <button class="btn-primary btn-connect" :disabled="connecting" @click="handleConnect">
          <span class="btn-wallet-icon">◈</span>
          {{ connecting ? '连接中...' : '连接钱包' }}
        </button>
      </div>

      <template v-else>
        <div class="wallet-bar">
          <span class="wallet-label">当前地址</span>
          <span class="wallet-addr">{{ shortAddress(address) }}</span>
        </div>

        <div v-if="loading" class="loading-state">
          <div class="loader"></div>
          <span>加载中...</span>
        </div>
        <div v-else-if="claims.length === 0" class="empty-claims">
          <p class="text-muted">暂无领取记录，去领取页参与空投吧。</p>
          <router-link to="/claim">
            <button class="btn-secondary">去领取</button>
          </router-link>
        </div>
        <div v-else>
          <div class="table-wrap">
          <table class="claims-table">
            <thead>
              <tr>
                <th>活动</th>
                <th>数量 (CBW)</th>
                <th>领取时间</th>
                <th>TxHash</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="cl in claims" :key="cl.id">
                <td class="campaign-cell">{{ cl.campaign_name }}</td>
                <td class="amount-cell">{{ cl.amount }}</td>
                <td>{{ formatDate(cl.claimed_at) }}</td>
                <td class="tx-cell">{{ cl.tx_hash || '-' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
          <div class="history-footer">
            <router-link to="/claim" class="history-back">← 返回领取</router-link>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue'
import { useWallet } from '../composables/useWallet'
import { getMyClaims } from '../api'

const { address, isConnected, connect } = useWallet()
const connecting = ref(false)
const loading = ref(false)
const claims = ref([])

function shortAddress(addr) {
  if (!addr) return ''
  return addr.slice(0, 6) + '...' + addr.slice(-4)
}

function formatDate(iso) {
  if (!iso) return '-'
  return new Date(iso).toLocaleString('zh-CN')
}

async function loadClaims() {
  if (!address.value) return
  loading.value = true
  try {
    claims.value = await getMyClaims(address.value)
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

watch(address, loadClaims)

async function handleConnect() {
  connecting.value = true
  try {
    await connect()
  } finally {
    connecting.value = false
  }
}

onMounted(() => {
  if (isConnected.value) loadClaims()
})
</script>

<style scoped>
.history-tip {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 20px;
  margin-bottom: 24px;
  background: rgba(0, 240, 255, 0.04);
  border: 1px solid var(--border);
  border-radius: 12px;
  font-size: 0.9rem;
  color: var(--text-dim);
}
.tip-icon {
  color: var(--accent);
  font-size: 0.9rem;
  flex-shrink: 0;
}
.history-card {
  max-width: 800px;
  margin: 0 auto;
}
.history-footer {
  margin-top: 24px;
  padding-top: 20px;
  border-top: 1px solid var(--border);
}
.history-back {
  font-family: var(--font-display);
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--accent);
  letter-spacing: 0.04em;
}

.history-desc {
  color: var(--text-dim);
  margin-bottom: 28px;
  font-size: 1rem;
}

.connect-section {
  padding: 24px 0;
}
.btn-connect {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  padding: 18px 32px;
  font-size: 1.05rem;
}
.btn-wallet-icon {
  font-size: 1rem;
  opacity: 0.9;
}

.wallet-bar {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 16px 20px;
  background: rgba(0, 240, 255, 0.04);
  border: 1px solid var(--border);
  border-radius: 12px;
  margin-bottom: 28px;
}
.wallet-label {
  font-size: 0.75rem;
  color: var(--text-dim);
  text-transform: uppercase;
  letter-spacing: 0.1em;
}
.wallet-addr {
  font-family: var(--font-display);
  font-size: 1rem;
  color: var(--accent);
  letter-spacing: 0.05em;
}

.loading-state {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 48px;
  color: var(--text-dim);
}
.loader {
  width: 24px;
  height: 24px;
  border: 2px solid var(--border);
  border-top-color: var(--accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}
@keyframes spin {
  to { transform: rotate(360deg); }
}

.empty-claims {
  text-align: center;
  padding: 48px 24px;
}
.empty-claims .btn-secondary {
  margin-top: 16px;
}

.table-wrap {
  overflow-x: auto;
  margin-top: 8px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: rgba(5, 10, 22, 0.4);
}
.claims-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.95rem;
}
.claims-table th,
.claims-table td {
  padding: 16px 20px;
  text-align: left;
  border-bottom: 1px solid var(--border);
}
.claims-table th {
  font-family: var(--font-display);
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--accent);
  background: rgba(0, 240, 255, 0.04);
}
.claims-table th:first-child {
  border-radius: 14px 0 0 0;
}
.claims-table tbody tr {
  transition: background 0.2s;
}
.claims-table tbody tr:hover {
  background: rgba(0, 240, 255, 0.03);
}
.claims-table tbody tr:last-child td {
  border-bottom: none;
}
.claims-table td {
  color: var(--text-dim);
  font-size: 0.9rem;
}
.campaign-cell {
  font-weight: 600;
  color: var(--text);
}
.amount-cell {
  font-family: var(--font-display);
  font-weight: 600;
  color: var(--success);
}
.tx-cell {
  font-family: monospace;
  font-size: 0.8rem;
  color: var(--text-dim);
}
</style>
