<template>
  <div class="login-page">
    <div class="login-left">
      <div class="brand-area">
        <div class="brand-icon">
          <svg viewBox="0 0 48 48" width="56" height="56" fill="none">
            <rect width="48" height="48" rx="12" fill="var(--primary)"/>
            <path d="M24 12L14 20v12l10 6 10-6V20L24 12z" stroke="#fff" stroke-width="2" fill="none"/>
            <path d="M24 26v8M14 20l10 6 10-6" stroke="#fff" stroke-width="2" fill="none"/>
          </svg>
        </div>
        <h1>CloudPan</h1>
        <p>安全、高效的个人云存储</p>
        <div class="features">
          <div class="feature-item">
            <el-icon :size="18"><Upload /></el-icon>
            <span>分片上传 · 断点续传</span>
          </div>
          <div class="feature-item">
            <el-icon :size="18"><Lightning /></el-icon>
            <span>秒传技术 · 极速体验</span>
          </div>
          <div class="feature-item">
            <el-icon :size="18"><Share /></el-icon>
            <span>安全分享 · 权限管控</span>
          </div>
        </div>
      </div>
    </div>
    <div class="login-right">
      <div class="form-card">
        <h2>{{ activeTab === 'login' ? '欢迎回来' : '创建账号' }}</h2>
        <p class="form-subtitle">{{ activeTab === 'login' ? '登录你的 CloudPan 账号' : '注册一个新的 CloudPan 账号' }}</p>
        <div class="tab-switch">
          <button :class="{ active: activeTab === 'login' }" @click="activeTab = 'login'">登录</button>
          <button :class="{ active: activeTab === 'register' }" @click="activeTab = 'register'">注册</button>
        </div>
        <form v-if="activeTab === 'login'" @submit.prevent="handleLogin" class="form">
          <div class="input-group">
            <label>用户名</label>
            <el-input v-model="loginForm.username" placeholder="请输入用户名" size="large" clearable />
          </div>
          <div class="input-group">
            <label>密码</label>
            <el-input v-model="loginForm.password" type="password" placeholder="请输入密码" size="large" show-password />
          </div>
          <el-button type="primary" size="large" native-type="submit" :loading="loading" class="submit-btn">登 录</el-button>
        </form>
        <form v-else @submit.prevent="handleRegister" class="form">
          <div class="input-group">
            <label>用户名</label>
            <el-input v-model="regForm.username" placeholder="3-32位字符" size="large" clearable />
          </div>
          <div class="input-group">
            <label>邮箱</label>
            <el-input v-model="regForm.email" placeholder="请输入邮箱" size="large" clearable />
          </div>
          <div class="input-group">
            <label>密码</label>
            <el-input v-model="regForm.password" type="password" placeholder="至少6位" size="large" show-password />
          </div>
          <el-button type="primary" size="large" native-type="submit" :loading="loading" class="submit-btn">注 册</el-button>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { userLogin, userRegister } from '@/api'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()
const activeTab = ref('login')
const loading = ref(false)
const loginForm = ref({ username: '', password: '' })
const regForm = ref({ username: '', email: '', password: '' })

const handleLogin = async () => {
  if (!loginForm.value.username || !loginForm.value.password) {
    ElMessage.warning('请填写用户名和密码')
    return
  }
  loading.value = true
  try {
    const res = await userLogin(loginForm.value)
    userStore.setToken(res.data.token)
    userStore.userInfo = res.data.user_info
    ElMessage.success('登录成功')
    router.push('/')
  } catch (e) {
    ElMessage.error(e.message || '登录失败')
  } finally {
    loading.value = false
  }
}

const handleRegister = async () => {
  const { username, email, password } = regForm.value
  if (!username || !email || !password) {
    ElMessage.warning('请填写完整信息')
    return
  }
  loading.value = true
  try {
    await userRegister(regForm.value)
    ElMessage.success('注册成功，请登录')
    activeTab.value = 'login'
    loginForm.value.username = username
  } catch (e) {
    ElMessage.error(e.message || '注册失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page { height: 100vh; display: flex; }
.login-left {
  flex: 1; background: linear-gradient(135deg, #637dff 0%, #4f6af0 50%, #7c5cf0 100%);
  display: flex; align-items: center; justify-content: center;
  color: #fff; position: relative; overflow: hidden;
}
.login-left::before {
  content: ''; position: absolute; width: 400px; height: 400px;
  border-radius: 50%; background: rgba(255,255,255,0.06); top: -100px; right: -100px;
}
.login-left::after {
  content: ''; position: absolute; width: 300px; height: 300px;
  border-radius: 50%; background: rgba(255,255,255,0.04); bottom: -80px; left: -60px;
}
.brand-area { text-align: center; position: relative; z-index: 1; }
.brand-icon { margin-bottom: 20px; }
.brand-area h1 { font-size: 36px; font-weight: 700; margin-bottom: 8px; letter-spacing: -0.5px; }
.brand-area > p { font-size: 16px; opacity: 0.8; margin-bottom: 40px; }
.features { text-align: left; display: inline-block; }
.feature-item { display: flex; align-items: center; gap: 10px; padding: 8px 0; font-size: 14px; opacity: 0.85; }
.login-right { width: 480px; display: flex; align-items: center; justify-content: center; background: #fff; }
.form-card { width: 360px; }
.form-card h2 { font-size: 24px; font-weight: 600; color: var(--text-primary); margin-bottom: 4px; }
.form-subtitle { font-size: 14px; color: var(--text-secondary); margin-bottom: 28px; }
.tab-switch {
  display: flex; gap: 0; margin-bottom: 28px;
  background: var(--bg); border-radius: 8px; padding: 3px;
}
.tab-switch button {
  flex: 1; padding: 8px 0; border: none; background: none;
  font-size: 14px; color: var(--text-secondary); cursor: pointer;
  border-radius: 6px; transition: all 0.2s;
}
.tab-switch button.active {
  background: #fff; color: var(--primary); box-shadow: 0 1px 3px rgba(0,0,0,0.08); font-weight: 500;
}
.form { display: flex; flex-direction: column; gap: 18px; }
.input-group label { display: block; font-size: 13px; font-weight: 500; color: var(--text-regular); margin-bottom: 6px; }
.submit-btn { width: 100%; margin-top: 4px; height: 44px; font-size: 15px; border-radius: 8px; }
@media (max-width: 900px) { .login-left { display: none; } .login-right { width: 100%; } }
</style>
