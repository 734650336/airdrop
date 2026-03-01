import { ref, computed } from 'vue'
import { createWalletClient, custom } from 'viem'

const address = ref(null)
const chainId = ref(null)

export function useWallet() {
  const isConnected = computed(() => !!address.value)

  async function connect() {
    if (typeof window?.ethereum === 'undefined') {
      throw new Error('请安装 MetaMask 或其他 Web3 钱包')
    }
    const [acc] = await window.ethereum.request({ method: 'eth_requestAccounts' })
    const chainIdHex = await window.ethereum.request({ method: 'eth_chainId' })
    address.value = acc
    chainId.value = parseInt(chainIdHex, 16)
    return acc
  }

  async function disconnect() {
    address.value = null
    chainId.value = null
  }

  async function signMessage(message) {
    if (!address.value || !window.ethereum) throw new Error('请先连接钱包')
    const hex = '0x' + Array.from(new TextEncoder().encode(message))
      .map((b) => b.toString(16).padStart(2, '0'))
      .join('')
    const sig = await window.ethereum.request({
      method: 'personal_sign',
      params: [hex, address.value],
    })
    return sig
  }

  return { address, chainId, isConnected, connect, disconnect, signMessage }
}

export function getWalletAddress() {
  return address
}
