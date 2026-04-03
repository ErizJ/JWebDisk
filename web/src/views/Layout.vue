<template>
  <div class="layout">
    <header class="header">
      <div class="header-left">
        <svg viewBox="0 0 48 48" width="32" height="32" fill="none" class="header-logo-icon">
          <rect width="48" height="48" rx="10" fill="var(--primary)"/>
          <path d="M24 12L14 20v12l10 6 10-6V20L24 12z" stroke="#fff" stroke-width="2.5" fill="none"/>
          <path d="M24 26v8M14 20l10 6 10-6" stroke="#fff" stroke-width="2.5" fill="none"/>
        </svg>
        <span class="header-title">CloudPan</span>
      </div>

      <div class="header-center">
        <el-input
          v-model="searchText"
          placeholder="搜索文件..."
          prefix-icon="Search"
          clearable
          class="search-input"
        />
      </div>

      <div class="header-right">
        <el-dropdown trigger="click" @command="handleCommand">
          <div class="avatar-wrap">
            <div class="avatar">{{ (userStore.userInfo?.username || 'U')[0].toUpperCase() }}</div>
            <span class="username">{{ userStore.userInfo?.username || '用户' }}</span>
            <el-icon :size="12"><ArrowDown /></el-icon>
          </div>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item disabled>
                <div style="line-height:1.6">
                  <div style="font-weight:500;color:var(--text-primary)">{{ userStore.userInfo?.username }}</div>
                  <div style="font-size:12px;color:var(--text-secondary)">
                    已用 {{ formatSize(userStore.userInfo?.used_space) }} / {{ formatSize(userStore.userInfo?.total_space) }}
                  </div>
                </div>
              </el-dropdown-item>
              <el-dropdown-item divided command="logout">
                <el-icon><SwitchButton /></el-icon> 退出登录
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </header>

    <div class="body">
      <aside class="sidebar">
        <div class="upload-btn-wrap">
          <el-button type="primary" class="upload-btn" @click="$router.push({ path: '/files', query: { upload: '1' } })">
            <el-icon :size="18"><Upload /></el-icon>
            <span>上传文件</span>
          </el-button>
        </div>

        <nav class="nav-menu">
          <router-link to="/files" class="nav-item" :class="{ active: route.path === '/files' }">
            <el-icon :size="20"><FolderOpened /></el-icon>
            <span>全部文件</span>
          </router-link>
          <router-link to="/share" class="nav-item" :class="{ active: route.path === '/share' }">
            <el-icon :size="20"><Share /></el-icon>
            <span>我的分享</span>
          </router-link>
          <div class="nav-item disabled">
            <el-icon :size="20"><Clock /></el-icon>
            <span>最近使用</span>
          </div>
          <div class="nav-item disabled">
            <el-icon :size="20"><Delete /></el-icon>
            <span>回收站</span>
          </div>
        </nav>

        <div class="sidebar-bottom">
          <div class="space-section">
            <div class="space-header">
              <span class="space-label">存储空间</span>
              <span class="space-value">{{ formatSize(userStore.userInfo?.used_space) }} / {{ formatSize(userStore.userInfo?.total_space) }}</span>
            </div>
            <div class="space-bar">
              <div class="space-bar-fill" :style="{ width: userStore.spacePercent() + '%' }" :class="{ danger: userStore.spacePercent() > 90 }"></div>
            </div>
          </div>
        </div>
      </aside>

      <main class="content">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { formatSize } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const searchText = ref('')

onMounted(() => { userStore.fetchUserInfo() })

const handleCommand = (cmd) => {
  if (cmd === 'logout') { userStore.logout(); router.push('/login') }
}
</script>

<style scoped>
.layout { height: 100vh; display: flex; flex-direction: column; background: var(--bg); }

/* Header */
.header {
  height: var(--header-height); background: var(--bg-white);
  border-bottom: 1px solid var(--border);
  display: flex; align-items: center; padding: 0 20px;
  flex-shrink: 0; z-index: 10;
}
.header-left { display: flex; align-items: center; gap: 10px; width: var(--sidebar-width); flex-shrink: 0; }
.header-title { font-size: 18px; font-weight: 700; color: var(--text-primary); letter-spacing: -0.3px; }
.header-center { flex: 1; display: flex; justify-content: center; max-width: 480px; margin: 0 auto; }
.search-input { width: 100%; }
.search-input :deep(.el-input__wrapper) {
  border-radius: 20px; background: var(--bg); box-shadow: none !important;
  border: 1px solid transparent; transition: all 0.2s;
}
.search-input :deep(.el-input__wrapper:hover),
.search-input :deep(.el-input__wrapper.is-focus) {
  border-color: var(--primary); background: #fff;
}
.header-right { width: var(--sidebar-width); display: flex; justify-content: flex-end; flex-shrink: 0; }
.avatar-wrap {
  display: flex; align-items: center; gap: 8px; cursor: pointer;
  padding: 4px 8px; border-radius: 8px; transition: background 0.2s;
}
.avatar-wrap:hover { background: var(--bg); }
.avatar {
  width: 32px; height: 32px; border-radius: 50%;
  background: var(--primary); color: #fff;
  display: flex; align-items: center; justify-content: center;
  font-size: 14px; font-weight: 600;
}
.username { font-size: 14px; color: var(--text-regular); }

/* Body */
.body { flex: 1; display: flex; overflow: hidden; }

/* Sidebar */
.sidebar {
  width: var(--sidebar-width); background: var(--bg-white);
  border-right: 1px solid var(--border);
  display: flex; flex-direction: column; flex-shrink: 0;
  padding: 16px 12px;
}
.upload-btn-wrap { margin-bottom: 20px; }
.upload-btn {
  width: 100%; height: 42px; border-radius: 8px;
  font-size: 14px; font-weight: 500;
  display: flex; align-items: center; justify-content: center; gap: 6px;
}
.nav-menu { display: flex; flex-direction: column; gap: 2px; }
.nav-item {
  display: flex; align-items: center; gap: 12px;
  padding: 10px 14px; border-radius: 8px;
  font-size: 14px; color: var(--text-regular);
  cursor: pointer; transition: all 0.15s;
  text-decoration: none;
}
.nav-item:hover { background: var(--bg); color: var(--text-primary); }
.nav-item.active { background: var(--primary-light); color: var(--primary); font-weight: 500; }
.nav-item.disabled { color: var(--text-placeholder); cursor: default; }
.nav-item.disabled:hover { background: none; color: var(--text-placeholder); }

/* Sidebar bottom */
.sidebar-bottom { margin-top: auto; padding: 0 4px; }
.space-section { padding: 16px 0; }
.space-header { display: flex; justify-content: space-between; margin-bottom: 8px; }
.space-label { font-size: 12px; color: var(--text-secondary); }
.space-value { font-size: 12px; color: var(--text-secondary); }
.space-bar {
  height: 4px; background: #e8eaed; border-radius: 2px; overflow: hidden;
}
.space-bar-fill {
  height: 100%; background: var(--primary); border-radius: 2px;
  transition: width 0.3s;
}
.space-bar-fill.danger { background: #f56c6c; }

/* Content */
.content {
  flex: 1; overflow: auto; background: var(--bg-white);
  border-radius: var(--radius-lg) 0 0 0;
  margin-top: 0;
}
</style>
