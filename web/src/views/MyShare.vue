<template>
  <div class="share-page">
    <div class="page-header">
      <h3>我的分享</h3>
      <span class="share-count" v-if="shares.length">共 {{ shares.length }} 个分享</span>
    </div>

    <div class="share-list" v-loading="loading">
      <div v-if="!loading && shares.length === 0" class="empty-state">
        <el-icon :size="56" color="var(--text-placeholder)"><Share /></el-icon>
        <p>暂无分享</p>
        <span>在文件列表中选择文件创建分享</span>
      </div>

      <div v-else class="share-cards">
        <div v-for="item in shares" :key="item.id" class="share-card">
          <div class="share-card-left">
            <div class="share-icon">
              <el-icon :size="20"><Link /></el-icon>
            </div>
            <div class="share-info">
              <div class="share-code">/s/{{ item.share_code }}</div>
              <div class="share-meta">
                <span v-if="item.extract_pwd" class="meta-tag">提取码: {{ item.extract_pwd }}</span>
                <span class="meta-tag">{{ item.expire_at ? '过期: ' + formatTime(item.expire_at) : '永久有效' }}</span>
                <span class="meta-tag">访问 {{ item.view_count }}{{ item.max_views ? '/' + item.max_views : '' }} 次</span>
              </div>
            </div>
          </div>
          <div class="share-card-right">
            <el-button size="small" @click="copyLink(item)">
              <el-icon><CopyDocument /></el-icon> 复制
            </el-button>
            <el-button size="small" type="danger" plain @click="handleCancel(item)">
              <el-icon><Delete /></el-icon> 取消
            </el-button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listShares, cancelShare } from '@/api'
import { formatTime } from '@/utils/format'

const shares = ref([])
const loading = ref(false)

const loadShares = async () => {
  loading.value = true
  try {
    const res = await listShares()
    shares.value = res.data || []
  } finally {
    loading.value = false
  }
}

const copyLink = (row) => {
  const text = row.extract_pwd
    ? `${window.location.origin}/s/${row.share_code} 提取码: ${row.extract_pwd}`
    : `${window.location.origin}/s/${row.share_code}`
  navigator.clipboard.writeText(text)
  ElMessage.success('已复制到剪贴板')
}

const handleCancel = async (row) => {
  try {
    await ElMessageBox.confirm('取消后分享链接将失效，确定取消？', '取消分享', {
      confirmButtonText: '确定取消',
      cancelButtonText: '保留',
      type: 'warning',
    })
    await cancelShare(row.id)
    ElMessage.success('已取消分享')
    loadShares()
  } catch {}
}

onMounted(loadShares)
</script>

<style scoped>
.share-page { height: 100%; display: flex; flex-direction: column; }
.page-header {
  display: flex; align-items: center; gap: 12px;
  padding: 16px 24px; border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}
.page-header h3 { font-size: 16px; font-weight: 600; color: var(--text-primary); }
.share-count { font-size: 13px; color: var(--text-secondary); }
.share-list { flex: 1; overflow: auto; padding: 16px 24px; }

.empty-state {
  display: flex; flex-direction: column; align-items: center;
  justify-content: center; height: 300px; gap: 8px;
}
.empty-state p { font-size: 16px; color: var(--text-secondary); margin-top: 8px; }
.empty-state span { font-size: 13px; color: var(--text-placeholder); }

.share-cards { display: flex; flex-direction: column; gap: 8px; }
.share-card {
  display: flex; align-items: center; justify-content: space-between;
  padding: 14px 18px; background: var(--bg);
  border-radius: var(--radius); transition: all 0.15s;
}
.share-card:hover { background: var(--primary-light); }
.share-card-left { display: flex; align-items: center; gap: 14px; flex: 1; min-width: 0; }
.share-icon {
  width: 40px; height: 40px; border-radius: 10px;
  background: var(--bg-white); color: var(--primary);
  display: flex; align-items: center; justify-content: center;
  flex-shrink: 0;
}
.share-info { min-width: 0; }
.share-code { font-size: 14px; font-weight: 500; color: var(--text-primary); margin-bottom: 4px; }
.share-meta { display: flex; gap: 12px; flex-wrap: wrap; }
.meta-tag { font-size: 12px; color: var(--text-secondary); }
.share-card-right { display: flex; gap: 8px; flex-shrink: 0; }
</style>
