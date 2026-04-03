import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getUserInfo } from '@/api'

export const useUserStore = defineStore('user', () => {
  const userInfo = ref(null)
  const token = ref(localStorage.getItem('token') || '')

  const setToken = (t) => {
    token.value = t
    localStorage.setItem('token', t)
  }

  const fetchUserInfo = async () => {
    try {
      const res = await getUserInfo()
      userInfo.value = res.data
    } catch {
      // mock 模式下忽略错误
    }
  }

  const logout = () => {
    token.value = ''
    userInfo.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('mock_username')
  }

  const spacePercent = () => {
    if (!userInfo.value) return 0
    return Math.round((userInfo.value.used_space / userInfo.value.total_space) * 100)
  }

  return { userInfo, token, setToken, fetchUserInfo, logout, spacePercent }
})
