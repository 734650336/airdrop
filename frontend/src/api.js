const API = '/api'

export async function getInfo() {
  const r = await fetch(`${API}/info`)
  if (!r.ok) throw new Error('获取信息失败')
  return r.json()
}

export async function getStats() {
  const r = await fetch(`${API}/stats`)
  if (!r.ok) throw new Error('获取统计失败')
  return r.json()
}

export async function getCampaigns() {
  const r = await fetch(`${API}/campaigns`)
  if (!r.ok) throw new Error('获取活动列表失败')
  const data = await r.json()
  return data.campaigns || []
}

export async function getCampaign(id) {
  const r = await fetch(`${API}/campaigns/${id}`)
  if (!r.ok) throw new Error('获取活动失败')
  return r.json()
}

export async function checkEligibility(campaignId, address) {
  const r = await fetch(`${API}/campaigns/${campaignId}/eligibility/${encodeURIComponent(address)}`)
  if (!r.ok) throw new Error('检查资格失败')
  return r.json()
}

export async function claim(campaignId, address, signature, message) {
  const r = await fetch(`${API}/claim`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ campaign_id: campaignId, address, signature, message }),
  })
  const data = await r.json().catch(() => ({}))
  if (!r.ok) throw new Error(data.error || '领取失败')
  return data
}

export async function reportTx(campaignId, address, txHash) {
  const r = await fetch(`${API}/claim/report-tx`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ campaign_id: campaignId, address, tx_hash: txHash }),
  })
  const data = await r.json().catch(() => ({}))
  if (!r.ok) throw new Error(data.error || '上报失败')
  return data
}

export async function getMyClaims(address) {
  const r = await fetch(`${API}/claims/${encodeURIComponent(address)}`)
  if (!r.ok) throw new Error('获取领取记录失败')
  const data = await r.json()
  return data.claims || []
}

// Admin
export async function adminLogin(username, password) {
  const r = await fetch(`${API}/admin/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })
  const data = await r.json().catch(() => ({}))
  if (!r.ok) throw new Error(data.error || '登录失败')
  return data
}

function authHeaders() {
  const token = localStorage.getItem('admin_token')
  return { Authorization: `Bearer ${token}` }
}

export async function createCampaign(body) {
  const r = await fetch(`${API}/admin/campaigns`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...authHeaders() },
    body: JSON.stringify(body),
  })
  const data = await r.json().catch(() => ({}))
  if (!r.ok) throw new Error(data.error || '创建失败')
  return data
}

export async function updateCampaign(id, body) {
  const r = await fetch(`${API}/admin/campaigns/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', ...authHeaders() },
    body: JSON.stringify(body),
  })
  const data = await r.json().catch(() => ({}))
  if (!r.ok) throw new Error(data.error || '更新失败')
  return data
}

export async function deleteCampaign(id) {
  const r = await fetch(`${API}/admin/campaigns/${id}`, {
    method: 'DELETE',
    headers: authHeaders(),
  })
  if (!r.ok) {
    const data = await r.json().catch(() => ({}))
    throw new Error(data.error || '删除失败')
  }
}

export async function getWhitelist(campaignId) {
  const r = await fetch(`${API}/admin/campaigns/${campaignId}/whitelist`, { headers: authHeaders() })
  if (!r.ok) throw new Error('获取白名单失败')
  const data = await r.json()
  return data.whitelist || []
}

export async function addWhitelist(campaignId, address, amount) {
  const r = await fetch(`${API}/admin/campaigns/${campaignId}/whitelist`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...authHeaders() },
    body: JSON.stringify({ address, amount }),
  })
  const data = await r.json().catch(() => ({}))
  if (!r.ok) throw new Error(data.error || '添加失败')
  return data
}

export async function bulkAddWhitelist(campaignId, entries) {
  const r = await fetch(`${API}/admin/campaigns/${campaignId}/whitelist/bulk`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...authHeaders() },
    body: JSON.stringify({ entries }),
  })
  const data = await r.json().catch(() => ({}))
  if (!r.ok) throw new Error(data.error || '批量添加失败')
  return data
}

export async function removeWhitelist(campaignId, address) {
  const r = await fetch(`${API}/admin/campaigns/${campaignId}/whitelist/${encodeURIComponent(address)}`, {
    method: 'DELETE',
    headers: authHeaders(),
  })
  if (!r.ok) {
    const data = await r.json().catch(() => ({}))
    throw new Error(data.error || '移除失败')
  }
}

export async function getClaims(campaignId) {
  const r = await fetch(`${API}/admin/campaigns/${campaignId}/claims`, { headers: authHeaders() })
  if (!r.ok) throw new Error('获取领取记录失败')
  const data = await r.json()
  return data.claims || []
}
