<template>
  <div class="app-wrap">
    <div class="orb orb-1" aria-hidden="true"></div>
    <div class="orb orb-2" aria-hidden="true"></div>
    <div class="orb orb-3" aria-hidden="true"></div>
    <header class="header">
      <router-link to="/" class="logo">
        <span class="logo-icon">◇</span>
        <span class="logo-text">CBW Airdrop</span>
      </router-link>
      <nav class="nav">
        <router-link to="/">首页</router-link>
        <router-link to="/claim">领取</router-link>
        <router-link to="/history">记录</router-link>
        <router-link to="/admin" class="admin-link">管理</router-link>
      </nav>
    </header>
    <main class="main">
      <router-view />
    </main>
  </div>
</template>

<script setup>
</script>

<style scoped>
.app-wrap {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.header {
  position: sticky;
  top: 0;
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 28px;
  background: rgba(3, 6, 15, 0.85);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  border-bottom: 1px solid rgba(0, 240, 255, 0.12);
  box-shadow: 0 4px 30px rgba(0, 0, 0, 0.3);
}

.logo {
  display: flex;
  align-items: center;
  gap: 10px;
  font-family: var(--font-display);
  font-weight: 700;
  font-size: 1.2rem;
  letter-spacing: 0.1em;
  color: var(--text);
  text-decoration: none;
  transition: text-shadow 0.3s;
}
.logo:hover {
  text-shadow: 0 0 24px var(--accent-glow);
}
.logo-icon {
  color: var(--accent);
  font-size: 1rem;
  filter: drop-shadow(0 0 8px var(--accent-glow));
  animation: pulse-icon 2s ease-in-out infinite;
}
@keyframes pulse-icon {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.7; }
}

.nav {
  display: flex;
  gap: 8px;
}
.nav a {
  padding: 10px 18px;
  border-radius: 10px;
  color: var(--text-dim);
  font-family: var(--font-display);
  font-weight: 500;
  font-size: 0.85rem;
  letter-spacing: 0.06em;
  transition: all 0.25s;
}
.nav a:hover {
  color: var(--accent);
  background: rgba(0, 240, 255, 0.06);
}
.nav a.router-link-active {
  color: var(--accent);
  background: rgba(0, 240, 255, 0.1);
  box-shadow: 0 0 20px rgba(0, 240, 255, 0.15);
}
.admin-link {
  font-size: 0.8rem;
  opacity: 0.85;
}

.main {
  flex: 1;
  padding: 40px 0 60px;
}
</style>
