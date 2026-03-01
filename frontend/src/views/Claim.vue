<template>
  <div class="container claim-page">
    <div class="claim-layout">
      <div class="claim-main">
        <div class="claim-mini-steps">
          <span class="mini-step active">连接钱包</span>
          <span class="mini-step-arrow">→</span>
          <span class="mini-step">领取</span>
          <span class="mini-step-arrow">→</span>
          <span class="mini-step">完成</span>
        </div>
        <div class="card claim-card">
          <p class="section-label">Claim Airdrop</p>
          <h1 class="page-title">领取 CBW 空投</h1>
          <p class="claim-desc">连接钱包后直接领取，每日可领一次，先到先得。</p>

          <div v-if="!isConnected" class="connect-section">
            <button class="btn-primary btn-connect" :disabled="connecting" @click="handleConnect">
              <span class="btn-wallet-icon">◈</span>
              {{ connecting ? '连接中...' : '连接钱包' }}
            </button>
            <p class="error-msg" v-if="connectError">{{ connectError }}</p>
          </div>

          <template v-else>
            <div class="wallet-bar">
              <span class="wallet-label">当前地址</span>
              <span class="wallet-addr">{{ shortAddress(address) }}</span>
            </div>

            <div v-if="campaignsLoading" class="eligibility-box">
              <div class="loading-inline">
                <div class="loader small"></div>
                <span>加载活动中...</span>
              </div>
            </div>
            <div v-else-if="!selectedCampaignId" class="no-campaign">
              暂无可用活动
            </div>
            <div v-else class="eligibility-box">
              <template v-if="eligibilityLoading">
                <div class="loading-inline">
                  <div class="loader small"></div>
                  <span>检查资格中...</span>
                </div>
              </template>
              <template v-else-if="eligibility">
                <p v-if="eligibility.eligible" class="eligible-msg">
                  <span class="amount">{{ eligibility.amount }} CBW</span>
                  <span class="amount-label">可领取</span>
                </p>
                <p v-else class="ineligible-msg">{{ eligibility.message }}</p>
                <button
                  v-if="eligibility.eligible"
                  class="btn-primary btn-claim"
                  :disabled="claiming"
                  @click="handleClaim"
                >
                  {{ claiming ? '领取中...' : '立即领取' }}
                </button>
              </template>
            </div>

            <p class="error-msg" v-if="error">{{ error }}</p>
            <p class="success-msg" v-if="success">{{ success }}</p>
            <p v-if="txHash" class="tx-hash">
              <a :href="`https://sepolia.etherscan.io/tx/${txHash}`" target="_blank" rel="noopener">
                查看交易 {{ txHash.slice(0, 10) }}...
              </a>
            </p>
          </template>
        </div>
      </div>

      <aside class="claim-sidebar">
        <div class="sidebar-card sidebar-stats">
          <div class="sidebar-stat">
            <span class="sidebar-stat-value">{{ formatStat(stats.unique_addresses) }}</span>
            <span class="sidebar-stat-label">已发放地址数</span>
          </div>
          <div class="sidebar-stat">
            <span class="sidebar-stat-value">{{ formatStat(stats.total_claims) }}</span>
            <span class="sidebar-stat-label">累计领取次数</span>
          </div>
        </div>
        <div class="sidebar-card">
          <h3 class="sidebar-title">领取须知</h3>
          <ul class="sidebar-list">
            <li>每人每日可领取 <strong>10 CBW</strong>，仅限一次</li>
            <li>需使用支持的钱包（如 MetaMask）连接</li>
            <li>领取时需在钱包内确认交易并支付 gas</li>
            <li>发放总量 <strong>10,000,000 CBW</strong>，发完即止</li>
          </ul>
        </div>
        <div class="sidebar-card">
          <h3 class="sidebar-title">安全提示</h3>
          <p class="sidebar-text">请认准官方链接，切勿将助记词或私钥告知任何人。领取时您将直接与链上合约交互。</p>
        </div>
        <router-link to="/history" class="sidebar-link">
          <span>查看我的领取记录</span>
          <span class="arrow">→</span>
        </router-link>
      </aside>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { createWalletClient, custom } from 'viem'
import { mainnet, sepolia } from 'viem/chains'

const CHAINS = { 1: mainnet, 11155111: sepolia }
import { useWallet } from '../composables/useWallet'
import { getCampaigns, checkEligibility, claim, reportTx, getStats } from '../api'

const { address, isConnected, connect, signMessage } = useWallet()

const VAULT_CLAIM_ABI = [
  {
    inputs: [
      { name: 'to', type: 'address' },
      { name: 'amount', type: 'uint256' },
      { name: 'nonce', type: 'uint256' },
      { name: 'deadline', type: 'uint256' },
      { name: 'signature', type: 'bytes' },
    ],
    name: 'claim',
    outputs: [],
    stateMutability: 'nonpayable',
    type: 'function',
  },
]
const stats = ref({ unique_addresses: 0, total_claims: 0 })

function formatStat(n) {
  if (n == null || n === undefined) return '0'
  return Number(n).toLocaleString()
}

const connecting = ref(false)
const connectError = ref('')
const campaigns = ref([])
const selectedCampaignId = ref(null)
const eligibility = ref(null)
const eligibilityLoading = ref(false)
const claiming = ref(false)
const error = ref('')
const success = ref('')

const activeCampaigns = computed(() => {
  return campaigns.value.filter((c) => c.active)
})

function shortAddress(addr) {
  if (!addr) return ''
  return addr.slice(0, 6) + '...' + addr.slice(-4)
}

async function handleConnect() {
  connecting.value = true
  connectError.value = ''
  try {
    await connect()
  } catch (e) {
    connectError.value = e.message || '连接失败'
  } finally {
    connecting.value = false
  }
}

async function fetchEligibility() {
  if (!selectedCampaignId.value || !address.value) {
    eligibility.value = null
    return
  }
  eligibilityLoading.value = true
  eligibility.value = null
  try {
    eligibility.value = await checkEligibility(
      selectedCampaignId.value,
      address.value
    )
  } catch (e) {
    error.value = e.message
  } finally {
    eligibilityLoading.value = false
  }
}

watch([selectedCampaignId, address], fetchEligibility)

const txHash = ref('')

async function handleClaim() {
  if (!eligibility.value?.eligible || !address.value) return
  claiming.value = true
  error.value = ''
  success.value = ''
  txHash.value = ''
  const message = `Claim CBW airdrop for ${address.value} at ${Date.now()}`
  try {
    const sig = await signMessage(message)
    const res = await claim(selectedCampaignId.value, address.value, sig, message)
    const { signature: s } = res
    if (!s?.vault_address) throw new Error('未返回领取签名')

    const chain = CHAINS[s.chain_id] || sepolia
    const client = createWalletClient({
      chain,
      transport: custom(window.ethereum),
    })
    const [acc] = await client.getAddresses()
    if (!acc) throw new Error('请连接钱包')

    const hash = await client.writeContract({
      address: s.vault_address,
      abi: VAULT_CLAIM_ABI,
      functionName: 'claim',
      args: [
        address.value,
        BigInt(s.amount_wei),
        BigInt(s.nonce),
        BigInt(s.deadline),
        s.signature,
      ],
      account: acc,
    })
    txHash.value = hash
    await reportTx(selectedCampaignId.value, address.value, hash)
    success.value = `领取成功！数量：${eligibility.value.amount} CBW`
    eligibility.value = await checkEligibility(
      selectedCampaignId.value,
      address.value
    )
    getStats().then((st) => (stats.value = st)).catch(() => {})
  } catch (e) {
    error.value = e.message || '领取失败'
  } finally {
    claiming.value = false
  }
}

const campaignsLoading = ref(true)

onMounted(async () => {
  try {
    campaigns.value = await getCampaigns()
  } catch (e) {
    error.value = e.message
  } finally {
    campaignsLoading.value = false
  }
  getStats().then((s) => (stats.value = s)).catch(() => {})
})

watch(
  () => activeCampaigns.value,
  (list) => {
    if (list.length > 0 && !selectedCampaignId.value) {
      selectedCampaignId.value = list[0].id
    }
  },
  { immediate: true }
)
</script>

<style scoped>
.claim-page {
  max-width: 1000px;
}

.claim-layout {
  display: grid;
  grid-template-columns: 1fr 320px;
  gap: 32px;
  align-items: start;
}
@media (max-width: 900px) {
  .claim-layout {
    grid-template-columns: 1fr;
  }
}

.claim-mini-steps {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 20px;
  font-family: var(--font-display);
  font-size: 0.8rem;
  letter-spacing: 0.06em;
  color: var(--text-dim);
}
.mini-step.active {
  color: var(--accent);
  font-weight: 600;
}
.mini-step-arrow {
  opacity: 0.5;
  font-size: 0.7rem;
}

.claim-main {
  min-width: 0;
}

.claim-card {
  margin: 0;
}

.claim-desc {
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
  margin-bottom: 24px;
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

.no-campaign {
  padding: 24px;
  text-align: center;
  color: var(--text-dim);
  background: rgba(0, 240, 255, 0.04);
  border: 1px solid var(--border);
  border-radius: 16px;
}

.eligibility-box {
  margin-top: 24px;
  padding: 24px;
  background: rgba(5, 10, 22, 0.6);
  border: 1px solid var(--border);
  border-radius: 16px;
}
.loading-inline {
  display: flex;
  align-items: center;
  gap: 12px;
  color: var(--text-dim);
}
.loader.small {
  width: 18px;
  height: 18px;
  border-width: 2px;
}
.eligible-msg {
  margin-bottom: 20px;
}
.eligible-msg .amount {
  display: block;
  font-family: var(--font-display);
  font-size: 1.75rem;
  font-weight: 700;
  color: var(--success);
  text-shadow: 0 0 30px var(--success-glow);
  letter-spacing: 0.05em;
}
.eligible-msg .amount-label {
  font-size: 0.9rem;
  color: var(--text-dim);
  margin-top: 4px;
  display: block;
}
.ineligible-msg {
  color: var(--text-dim);
  margin-bottom: 16px;
}
.btn-claim {
  padding: 16px 32px;
  font-size: 1rem;
}

.claim-sidebar {
  display: flex;
  flex-direction: column;
  gap: 20px;
  position: sticky;
  top: 100px;
}
.sidebar-card {
  background: var(--bg-card);
  backdrop-filter: blur(16px);
  border: 1px solid var(--border);
  border-radius: 16px;
  padding: 22px 20px;
}
.sidebar-stats {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}
.sidebar-stat {
  text-align: center;
  padding: 12px 0;
}
.sidebar-stat-value {
  display: block;
  font-family: var(--font-display);
  font-weight: 700;
  font-size: 1.25rem;
  color: var(--accent);
  letter-spacing: 0.03em;
  margin-bottom: 4px;
}
.sidebar-stat-label {
  font-size: 0.75rem;
  color: var(--text-dim);
  letter-spacing: 0.04em;
}
.sidebar-title {
  font-family: var(--font-display);
  font-size: 0.85rem;
  font-weight: 600;
  letter-spacing: 0.08em;
  color: var(--accent);
  margin-bottom: 14px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--border);
}
.sidebar-list {
  list-style: none;
  font-size: 0.9rem;
  color: var(--text-dim);
  line-height: 1.8;
}
.sidebar-list li {
  position: relative;
  padding-left: 16px;
}
.sidebar-list li::before {
  content: '';
  position: absolute;
  left: 0;
  top: 10px;
  width: 4px;
  height: 4px;
  background: var(--accent);
  border-radius: 50%;
  opacity: 0.8;
}
.sidebar-list strong {
  color: var(--accent);
  font-weight: 600;
}
.sidebar-text {
  font-size: 0.9rem;
  color: var(--text-dim);
  line-height: 1.65;
}
.sidebar-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  background: rgba(0, 240, 255, 0.06);
  border: 1px solid var(--border);
  border-radius: 12px;
  font-family: var(--font-display);
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--accent);
  letter-spacing: 0.04em;
  transition: border-color 0.2s, box-shadow 0.2s;
}
.sidebar-link:hover {
  border-color: var(--border-bright);
  box-shadow: 0 0 20px rgba(0, 240, 255, 0.1);
}
.sidebar-link .arrow {
  transition: transform 0.2s;
}
.sidebar-link:hover .arrow {
  transform: translateX(4px);
}
.tx-hash {
  margin-top: 12px;
  font-size: 0.9rem;
}
.tx-hash a {
  color: var(--accent);
  text-decoration: none;
}
.tx-hash a:hover {
  text-decoration: underline;
}
</style>
