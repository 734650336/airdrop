<template>
  <div class="container container-wide">
    <!-- 装饰：四角边框 -->
    <div class="corner corner-tl"></div>
    <div class="corner corner-tr"></div>
    <div class="corner corner-bl"></div>
    <div class="corner corner-br"></div>

    <div class="hero">
      <div class="hero-badge">OFFICIAL AIRDROP</div>
      <h1 class="hero-title">CBW 代币空投</h1>
      <p class="hero-desc">连接钱包，每日领取 CBW，先到先得 · 总量有限</p>
      <div class="hero-actions">
        <router-link to="/claim">
          <button class="btn-primary btn-hero">
            <span class="btn-icon">◆</span>
            立即领取
          </button>
        </router-link>
        <router-link to="/history">
          <button class="btn-secondary">领取记录</button>
        </router-link>
      </div>

      <!-- 数据统计条 -->
      <div class="stats-row">
        <div class="stat-card">
          <span class="stat-value">{{ formatStat(stats.unique_addresses) }}</span>
          <span class="stat-label">已发放地址数</span>
        </div>
        <div class="stat-card">
          <span class="stat-value">{{ formatStat(stats.total_claims) }}</span>
          <span class="stat-label">累计领取次数</span>
        </div>
        <div class="stat-card">
          <span class="stat-value">10,000,000</span>
          <span class="stat-label">发放总量 (CBW)</span>
        </div>
        <div class="stat-card">
          <span class="stat-value">10</span>
          <span class="stat-label">每人每日 (CBW)</span>
        </div>
        <div class="stat-card">
          <span class="stat-value">1</span>
          <span class="stat-label">每日领取次数</span>
        </div>
        <div class="stat-card">
          <span class="stat-value">开放</span>
          <span class="stat-label">领取条件</span>
        </div>
      </div>
    </div>

    <!-- 领取步骤 -->
    <div class="steps-section">
      <p class="section-label">How It Works</p>
      <h2 class="section-title">三步领取</h2>
      <div class="steps-row">
        <div class="step-item">
          <div class="step-num">01</div>
          <h3 class="step-title">连接钱包</h3>
          <p class="step-desc">使用 MetaMask、WalletConnect 等连接你的钱包地址</p>
        </div>
        <div class="step-line"></div>
        <div class="step-item">
          <div class="step-num">02</div>
          <h3 class="step-title">点击领取</h3>
          <p class="step-desc">在领取页签名确认，即可获得当日 CBW 空投</p>
        </div>
        <div class="step-line"></div>
        <div class="step-item">
          <div class="step-num">03</div>
          <h3 class="step-title">每日可领</h3>
          <p class="step-desc">每天可领取一次，记录可在「领取记录」中查看</p>
        </div>
      </div>
    </div>

    <!-- 特性标签 -->
    <div class="features-row">
      <span class="feature-tag">安全签名</span>
      <span class="feature-tag">即时到账</span>
      <span class="feature-tag">链上透明</span>
      <span class="feature-tag">无需白名单</span>
    </div>

    <div class="section">
      <p class="section-label">进行中的活动</p>
      <h2 class="section-title">选择活动领取</h2>
    </div>

    <div v-if="loading" class="loading-state">
      <div class="loader"></div>
      <span>加载中...</span>
    </div>
    <div v-else-if="campaigns.length === 0" class="card empty-state">
      <p class="text-muted">暂无进行中的空投活动，请稍后再试。</p>
    </div>
    <div v-else class="campaign-grid">
      <div
        v-for="c in activeCampaigns"
        :key="c.id"
        class="campaign-card"
        @click="$router.push(`/claim/${c.id}`)"
      >
        <div class="campaign-glow"></div>
        <div class="campaign-inner">
          <div class="campaign-header">
            <span class="campaign-badge">LIVE</span>
            <span class="campaign-name">{{ c.name }}</span>
          </div>
          <p class="campaign-desc">{{ c.description || '参与即领 CBW 代币' }}</p>
          <div class="campaign-meta">
            <div class="meta-item">
              <span class="meta-label">单次</span>
              <span class="meta-value">{{ c.token_amount }} CBW</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">截止</span>
              <span class="meta-value">{{ formatDate(c.end_at) }}</span>
            </div>
          </div>
          <div class="campaign-cta">
            <span>查看并领取</span>
            <span class="arrow">→</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 页脚 -->
    <footer class="page-footer">
      <div class="footer-inner">
        <span class="footer-logo">◇ CBW Airdrop</span>
        <span class="footer-dot">·</span>
        <span class="footer-text">官方空投 · 每日领取 · 先到先得</span>
      </div>
    </footer>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { getCampaigns, getStats } from '../api'

const campaigns = ref([])
const loading = ref(true)
const stats = ref({ unique_addresses: 0, total_claims: 0 })

function formatStat(n) {
  if (n == null || n === undefined) return '0'
  return Number(n).toLocaleString()
}

const activeCampaigns = computed(() => {
  const now = new Date().toISOString()
  return campaigns.value.filter(
    (c) => c.active && c.start_at <= now && c.end_at >= now
  )
})

function formatDate(iso) {
  if (!iso) return '-'
  return new Date(iso).toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

onMounted(async () => {
  try {
    const [campaignsRes, statsRes] = await Promise.all([
      getCampaigns(),
      getStats().catch(() => ({ unique_addresses: 0, total_claims: 0 })),
    ])
    campaigns.value = campaignsRes
    stats.value = statsRes
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.container-wide {
  position: relative;
}

.corner {
  position: absolute;
  width: 60px;
  height: 60px;
  border-color: var(--border);
  border-style: solid;
  border-width: 0;
  pointer-events: none;
  opacity: 0.6;
}
.corner-tl { top: 20px; left: 20px; border-top-width: 2px; border-left-width: 2px; border-radius: 8px 0 0 0; }
.corner-tr { top: 20px; right: 20px; border-top-width: 2px; border-right-width: 2px; border-radius: 0 8px 0 0; }
.corner-bl { bottom: 20px; left: 20px; border-bottom-width: 2px; border-left-width: 2px; border-radius: 0 0 0 8px; }
.corner-br { bottom: 20px; right: 20px; border-bottom-width: 2px; border-right-width: 2px; border-radius: 0 0 8px 0; }

.hero {
  text-align: center;
  padding: 52px 24px 48px;
  position: relative;
}
.hero-badge {
  display: inline-block;
  font-family: var(--font-display);
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.25em;
  color: var(--accent);
  margin-bottom: 20px;
  padding: 6px 14px;
  border: 1px solid var(--border-bright);
  border-radius: 6px;
  background: rgba(0, 240, 255, 0.06);
  box-shadow: 0 0 20px rgba(0, 240, 255, 0.1);
}
.hero-title {
  font-family: var(--font-display);
  font-weight: 800;
  font-size: clamp(2rem, 6vw, 3rem);
  letter-spacing: 0.08em;
  margin-bottom: 16px;
  background: linear-gradient(135deg, #fff 0%, var(--accent) 40%, var(--accent-purple) 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  line-height: 1.2;
}
.hero-desc {
  color: var(--text-dim);
  font-size: 1.1rem;
  max-width: 440px;
  margin: 0 auto 32px;
  line-height: 1.6;
}
.hero-actions {
  display: flex;
  gap: 16px;
  justify-content: center;
  flex-wrap: wrap;
  margin-bottom: 36px;
}
.btn-hero {
  padding: 18px 36px;
  font-size: 1.05rem;
  display: inline-flex;
  align-items: center;
  gap: 10px;
}
.btn-icon {
  font-size: 0.7rem;
  opacity: 0.9;
}

.stats-row {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 16px;
  max-width: 960px;
  margin: 0 auto;
}
.stat-card {
  background: var(--bg-card);
  backdrop-filter: blur(16px);
  border: 1px solid var(--border);
  border-radius: 14px;
  padding: 20px 16px;
  text-align: center;
  transition: border-color 0.25s, box-shadow 0.25s;
}
.stat-card:hover {
  border-color: var(--border-bright);
  box-shadow: 0 0 24px rgba(0, 240, 255, 0.08);
}
.stat-value {
  display: block;
  font-family: var(--font-display);
  font-weight: 700;
  font-size: 1.35rem;
  color: var(--accent);
  letter-spacing: 0.03em;
  margin-bottom: 6px;
}
.stat-label {
  font-size: 0.8rem;
  color: var(--text-dim);
  letter-spacing: 0.04em;
}
@media (max-width: 900px) {
  .stats-row { grid-template-columns: repeat(3, 1fr); }
}
@media (max-width: 640px) {
  .stats-row { grid-template-columns: repeat(2, 1fr); }
}

.steps-section {
  margin: 56px 0 48px;
  padding: 36px 24px;
  background: rgba(0, 240, 255, 0.02);
  border: 1px solid var(--border);
  border-radius: 20px;
}
.section-label {
  text-align: center;
  margin-bottom: 8px;
}
.section-title {
  text-align: center;
  font-family: var(--font-display);
  font-size: 1.35rem;
  font-weight: 600;
  letter-spacing: 0.05em;
  color: var(--text);
  margin-bottom: 32px;
}
.steps-row {
  display: flex;
  align-items: flex-start;
  justify-content: center;
  gap: 12px;
  flex-wrap: wrap;
  max-width: 880px;
  margin: 0 auto;
}
.step-item {
  flex: 1;
  min-width: 180px;
  max-width: 240px;
  text-align: center;
  padding: 0 12px;
}
.step-num {
  font-family: var(--font-display);
  font-size: 2rem;
  font-weight: 800;
  color: var(--accent);
  opacity: 0.9;
  margin-bottom: 12px;
  text-shadow: 0 0 20px var(--accent-glow);
}
.step-title {
  font-family: var(--font-display);
  font-size: 1rem;
  font-weight: 600;
  color: var(--text);
  margin-bottom: 8px;
  letter-spacing: 0.04em;
}
.step-desc {
  font-size: 0.9rem;
  color: var(--text-dim);
  line-height: 1.5;
}
.step-line {
  width: 24px;
  min-width: 24px;
  height: 2px;
  margin-top: 28px;
  background: linear-gradient(90deg, var(--border) 0%, var(--border-bright) 50%, var(--border) 100%);
  opacity: 0.6;
}
@media (max-width: 700px) {
  .step-line { width: 100%; height: 24px; margin: 0; background: linear-gradient(180deg, var(--border), var(--border)); }
  .steps-row { flex-direction: column; align-items: center; }
}

.features-row {
  display: flex;
  justify-content: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 40px;
}
.feature-tag {
  font-family: var(--font-display);
  font-size: 0.8rem;
  font-weight: 600;
  letter-spacing: 0.08em;
  padding: 10px 20px;
  border: 1px solid var(--border);
  border-radius: 999px;
  color: var(--text-dim);
  background: rgba(0, 240, 255, 0.04);
  transition: color 0.2s, border-color 0.2s;
}
.feature-tag:hover {
  color: var(--accent);
  border-color: var(--border-bright);
}

.section {
  margin-bottom: 24px;
}
.section .section-title {
  text-align: left;
  margin-bottom: 0;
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

.empty-state {
  text-align: center;
  padding: 48px 32px;
}

.campaign-grid {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.campaign-card {
  position: relative;
  background: var(--bg-card);
  backdrop-filter: blur(20px);
  border: 1px solid var(--border);
  border-radius: 20px;
  padding: 0;
  cursor: pointer;
  overflow: hidden;
  transition: all 0.35s ease;
}
.campaign-card:hover {
  border-color: var(--border-bright);
  transform: translateY(-4px);
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.4), 0 0 40px rgba(0, 240, 255, 0.12);
}
.campaign-glow {
  position: absolute;
  top: -50%;
  left: -50%;
  width: 200%;
  height: 200%;
  background: radial-gradient(circle at 50% 50%, rgba(0, 240, 255, 0.06) 0%, transparent 50%);
  pointer-events: none;
  opacity: 0;
  transition: opacity 0.35s;
}
.campaign-card:hover .campaign-glow {
  opacity: 1;
}
.campaign-inner {
  position: relative;
  padding: 28px 32px;
}
.campaign-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.campaign-badge {
  font-family: var(--font-display);
  font-size: 0.65rem;
  font-weight: 700;
  letter-spacing: 0.15em;
  color: var(--success);
  background: rgba(52, 211, 153, 0.15);
  padding: 4px 10px;
  border-radius: 6px;
  border: 1px solid rgba(52, 211, 153, 0.3);
}
.campaign-name {
  font-family: var(--font-display);
  font-weight: 600;
  font-size: 1.15rem;
  letter-spacing: 0.04em;
  color: var(--text);
}
.campaign-desc {
  color: var(--text-dim);
  font-size: 0.95rem;
  margin-bottom: 20px;
  line-height: 1.5;
}
.campaign-meta {
  display: flex;
  gap: 28px;
  margin-bottom: 20px;
}
.meta-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.meta-label {
  font-size: 0.75rem;
  color: var(--text-dim);
  text-transform: uppercase;
  letter-spacing: 0.1em;
}
.meta-value {
  font-family: var(--font-display);
  font-weight: 600;
  color: var(--accent);
  font-size: 1rem;
}
.campaign-cta {
  display: flex;
  align-items: center;
  gap: 8px;
  font-family: var(--font-display);
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--accent);
  letter-spacing: 0.05em;
}
.campaign-cta .arrow {
  transition: transform 0.25s;
}
.campaign-card:hover .campaign-cta .arrow {
  transform: translateX(6px);
}

.page-footer {
  margin-top: 56px;
  padding: 28px 24px;
  border-top: 1px solid var(--border);
  text-align: center;
}
.footer-inner {
  font-size: 0.9rem;
  color: var(--text-dim);
}
.footer-logo {
  font-family: var(--font-display);
  font-weight: 600;
  color: var(--accent);
  letter-spacing: 0.05em;
}
.footer-dot {
  margin: 0 12px;
  opacity: 0.5;
}
</style>
