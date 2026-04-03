<template>
  <div class="share-access-page">
    <div class="share-card">
      <div class="card-header">
        <svg viewBox="0 0 48 48" width="40" height="40" fill="none">
          <rect width="48" height="48" rx="10" fill="var(--primary)"/>
          <path d="M24 12L14 20v12l10 6 10-6V20L24 12z" stroke="#fff" stroke-width="2" fill="none"/>
          <path d="M24 26v8M14 20l10 6 10-6" stroke="#fff" stroke-width="2" fill="none"/>
        </svg>
        <h2>CloudPan 文件分享</h2>
      </div>

      <div v-if="!fileDetail" class="access-form">
        <div class="code-display">
          <el-icon :size="20" color="var(--primary)"><Link /></el-icon>
          <span>分享码: {{ code }}</span>
        </div>
        <el-input
          v-model="extractPwd"
          placeholder="请输入提取码（无密码可留空）"
          size="large"
          maxlength="8"
          class="pwd-input"
          @keyup.enter="handleAccess"
        />
        <el-button type="primary" size="large" class="access-btn" @click="handleAccess" :loading="loading">
          提取文件
        </el-button>
      </div>

      <div v-else class="file-result">
        <div class="file-card">
          <div class="file-card-icon">
            <el-icon :size="28" color="var(--primary)"><Document /></el-icon>
          </div>
          <div class="file-card-info">
            <div class="file-card-name">{{ fileDetail.file_name }}</div>
            <div class="file-card-meta">
              <span>{{ formatSize(fileDetail.file_size) }}</span>
              <span>·</span>
              <span>来自 {{ fileDetail.share_by }}</span>
              <template v-if="fileDetail.expire_at">
                <span>·</span>
                <span>{{ formatTime(fileDetail.expire_at) }} 过期</span>
              </template>
            </div>
          </div>
        </div>
        <el-button
          v-if="!fileDetail.is_dir"
          type="primary" size="large" class="download-btn"
          @click="handleDownload"
        >
          <el-icon><Download /></el-icon> 下载文件
        </el-button>
        <div v-else class="dir-notice">
          <el-icon><InfoFilled /></el-icon> 文件夹暂不支持直接下载
        </div>
      </div>
    </div>

    <div class="footer-text">CloudPan · 安全云存储</div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRoute } from 'vue-router'
import { accessShare } from '@/api'
import { formatSize, formatTime } from '@/utils/format'

const route = useRoute()
const code = route.params.code
const extractPwd = ref('')
const fileDetail = ref(null)
const loading = ref(false)

const handleAccess = async () => {
  loading.value = true
  try {
    const res = await accessShare({ share_code: code, extract_pwd: extractPwd.value })
    fileDetail.value = res.data.detail
  } catch {
    // http.js interceptor 已经显示了错误 toast，此处无需重复
  } finally {
    loading.value = false
  }
}

const handleDownload = () => {
  window.open(`/api/share/download/${code}?pwd=${encodeURIComponent(extractPwd.value)}`, '_blank')
}
</script>

<style scoped>
.share-access-page {
  min-height: 100vh; display: flex; flex-direction: column;
  align-items: center; justify-content: center;
  background: var(--bg); padding: 20px;
}
.share-card {
  width: 440px; background: var(--bg-white);
  border-radius: var(--radius-lg); padding: 36px;
  box-shadow: var(--shadow-md);
}
.card-header {
  display: flex; align-items: center; gap: 12px; margin-bottom: 28px;
}
.card-header h2 { font-size: 20px; font-weight: 600; color: var(--text-primary); }
.code-display {
  display: flex; align-items: center; gap: 8px;
  padding: 12px 16px; background: var(--bg); border-radius: 8px;
  font-size: 14px; color: var(--text-regular); margin-bottom: 16px;
}
.pwd-input { margin-bottom: 16px; }
.pwd-input :deep(.el-input__wrapper) { border-radius: 8px; }
.access-btn { width: 100%; height: 44px; border-radius: 8px; font-size: 15px; }

.file-result { }
.file-card {
  display: flex; align-items: center; gap: 14px;
  padding: 16px; background: var(--bg); border-radius: 10px;
}
.file-card-icon {
  width: 48px; height: 48px; border-radius: 10px;
  background: var(--primary-light);
  display: flex; align-items: center; justify-content: center; flex-shrink: 0;
}
.file-card-info { min-width: 0; }
.file-card-name {
  font-size: 15px; font-weight: 500; color: var(--text-primary);
  margin-bottom: 4px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.file-card-meta { display: flex; gap: 6px; font-size: 12px; color: var(--text-secondary); }
.download-btn { width: 100%; height: 44px; border-radius: 8px; font-size: 15px; margin-top: 20px; }
.dir-notice {
  display: flex; align-items: center; gap: 6px; justify-content: center;
  margin-top: 20px; padding: 12px; background: #fdf6ec;
  border-radius: 8px; font-size: 13px; color: #e6a23c;
}
.footer-text { margin-top: 32px; font-size: 12px; color: var(--text-placeholder); }
</style>
