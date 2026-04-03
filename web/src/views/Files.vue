<template>
  <div class="files-page">
    <!-- 顶部操作栏 -->
    <div class="page-header">
      <div class="breadcrumb-bar">
        <span class="breadcrumb-item root" @click="navigateTo(0)">
          <el-icon :size="16"><HomeFilled /></el-icon> 全部文件
        </span>
        <template v-for="(item, idx) in breadcrumbs" :key="item.id">
          <el-icon :size="12" class="breadcrumb-sep"><ArrowRight /></el-icon>
          <span class="breadcrumb-item" @click="navigateTo(item.id)">{{ item.name }}</span>
        </template>
      </div>
      <div class="actions">
        <el-button type="primary" class="action-btn" @click="triggerUpload">
          <el-icon><Upload /></el-icon> 上传
        </el-button>
        <el-button class="action-btn" @click="handleNewFolder">
          <el-icon><FolderAdd /></el-icon> 新建文件夹
        </el-button>
        <input ref="fileInputRef" type="file" multiple hidden @change="onFilesSelected" />
      </div>
    </div>

    <!-- 文件列表 -->
    <div class="file-list-wrap" v-loading="loading">
      <div v-if="!loading && fileList.length === 0" class="empty-state">
        <el-icon :size="64" color="var(--text-placeholder)"><FolderOpened /></el-icon>
        <p>暂无文件</p>
        <span>上传文件或新建文件夹开始使用</span>
      </div>

      <table v-else class="file-table">
        <thead>
          <tr>
            <th class="col-name">文件名</th>
            <th class="col-size">大小</th>
            <th class="col-time">修改时间</th>
            <th class="col-actions"></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="file in fileList"
            :key="file.id"
            class="file-row"
            @dblclick="handleDblClick(file)"
          >
            <td class="col-name">
              <div class="file-name-cell">
                <div class="file-icon" :class="{ 'is-dir': file.is_dir }">
                  <el-icon :size="22">
                    <component :is="getFileIcon(file.name, file.is_dir)" />
                  </el-icon>
                </div>
                <span class="file-name-text" :title="file.name">{{ file.name }}</span>
              </div>
            </td>
            <td class="col-size">{{ file.is_dir ? '-' : formatSize(file.size) }}</td>
            <td class="col-time">{{ formatTime(file.updated_at) }}</td>
            <td class="col-actions">
              <div class="row-actions">
                <el-tooltip content="下载" v-if="!file.is_dir">
                  <button class="icon-btn" @click.stop="handleDownload(file)">
                    <el-icon><Download /></el-icon>
                  </button>
                </el-tooltip>
                <el-tooltip content="分享">
                  <button class="icon-btn" @click.stop="handleShare(file)">
                    <el-icon><Share /></el-icon>
                  </button>
                </el-tooltip>
                <el-dropdown trigger="click" @command="(cmd) => handleMore(cmd, file)">
                  <button class="icon-btn" @click.stop>
                    <el-icon><MoreFilled /></el-icon>
                  </button>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item command="rename"><el-icon><Edit /></el-icon> 重命名</el-dropdown-item>
                      <el-dropdown-item command="move"><el-icon><Rank /></el-icon> 移动到</el-dropdown-item>
                      <el-dropdown-item command="delete" divided>
                        <span style="color:#f56c6c"><el-icon><Delete /></el-icon> 删除</span>
                      </el-dropdown-item>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 上传面板（底部浮动） -->
    <transition name="slide-up">
      <div v-if="uploadTasks.length > 0" class="upload-panel">
        <div class="upload-panel-header">
          <span @click="uploadPanelExpanded = !uploadPanelExpanded" style="flex:1;cursor:pointer;display:flex;align-items:center;gap:8px">
            上传列表 ({{ uploadTasks.length }})
            <el-icon :size="16"><component :is="uploadPanelExpanded ? 'ArrowDown' : 'ArrowUp'" /></el-icon>
          </span>
          <el-button link size="small" @click.stop="clearCompletedTasks" style="font-size:12px;color:var(--text-secondary)">清除已完成</el-button>
        </div>
        <div v-show="uploadPanelExpanded" class="upload-panel-body">
          <div v-for="task in uploadTasks" :key="task.name" class="upload-task">
            <div class="upload-task-icon">
              <el-icon :size="18" color="var(--text-secondary)"><Document /></el-icon>
            </div>
            <div class="upload-task-info">
              <div class="upload-task-name">{{ task.name }}</div>
              <el-progress
                :percentage="task.progress"
                :stroke-width="3"
                :show-text="false"
                :status="task.status === 'success' ? 'success' : task.status === 'exception' ? 'exception' : ''"
              />
            </div>
            <span class="upload-task-status" :class="task.status">{{ task.statusText }}</span>
          </div>
        </div>
      </div>
    </transition>

    <!-- 分享对话框 -->
    <el-dialog v-model="showShareDialog" title="创建分享链接" width="440px" :close-on-click-modal="false">
      <div class="share-dialog-body">
        <div class="share-file-info">
          <el-icon :size="20" color="var(--primary)"><Link /></el-icon>
          <span>{{ shareFileName }}</span>
        </div>
        <el-form label-position="top" class="share-form">
          <el-form-item label="有效期">
            <el-radio-group v-model="shareForm.expire_days">
              <el-radio-button :value="1">1天</el-radio-button>
              <el-radio-button :value="7">7天</el-radio-button>
              <el-radio-button :value="30">30天</el-radio-button>
              <el-radio-button :value="0">永久</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="提取码">
            <el-switch v-model="shareForm.has_pwd" active-text="需要提取码" inactive-text="无需提取码" />
          </el-form-item>
        </el-form>

        <div v-if="shareResult" class="share-result-card">
          <div class="share-result-row">
            <span class="share-result-label">链接</span>
            <code class="share-result-value">{{ shareResultUrl }}</code>
          </div>
          <div v-if="shareResult.extract_pwd" class="share-result-row">
            <span class="share-result-label">提取码</span>
            <code class="share-result-value pwd">{{ shareResult.extract_pwd }}</code>
          </div>
          <el-button type="primary" style="width:100%;margin-top:12px" @click="copyShareLink">
            <el-icon><CopyDocument /></el-icon> 复制链接及提取码
          </el-button>
        </div>
      </div>
      <template #footer>
        <el-button @click="showShareDialog = false">关闭</el-button>
        <el-button type="primary" @click="confirmShare" v-if="!shareResult">创建链接</el-button>
      </template>
    </el-dialog>

    <!-- 移动对话框 -->
    <el-dialog v-model="showMoveDialog" title="移动到" width="420px">
      <el-tree
        :data="folderTree"
        :props="{ label: 'name', children: 'children' }"
        node-key="id"
        highlight-current
        @node-click="handleTreeClick"
        default-expand-all
        class="move-tree"
      >
        <template #default="{ data }">
          <div class="tree-node">
            <el-icon color="var(--folder-color)" :size="18"><Folder /></el-icon>
            <span>{{ data.name }}</span>
          </div>
        </template>
      </el-tree>
      <template #footer>
        <el-button @click="showMoveDialog = false">取消</el-button>
        <el-button type="primary" @click="confirmMove">移动到此处</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'
import {
  listFiles, mkdir, renameFile, moveFile, deleteFile,
  getFileTree, createShare, getDownloadUrl,
} from '@/api'
import { chunkUpload } from '@/utils/uploader'
import { formatSize, formatTime, getFileIcon } from '@/utils/format'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const loading = ref(false)
const fileList = ref([])
const currentParentId = ref(0)
const breadcrumbs = ref([])
const fileInputRef = ref(null)

// 上传
const uploadTasks = ref([])
const uploadPanelExpanded = ref(true)

// 分享
const showShareDialog = ref(false)
const shareForm = ref({ user_file_id: 0, expire_days: 7, max_views: 0, has_pwd: true })
const shareResult = ref(null)
const shareFileName = ref('')
const shareResultUrl = computed(() =>
  shareResult.value ? window.location.origin + shareResult.value.share_url : ''
)

// 移动
const showMoveDialog = ref(false)
const folderTree = ref([])
const moveTargetId = ref(0)
const moveFileId = ref(0)

const loadFiles = async () => {
  loading.value = true
  try {
    const res = await listFiles(currentParentId.value)
    fileList.value = res.data || []
  } finally {
    loading.value = false
  }
}

const navigateTo = (parentId) => {
  currentParentId.value = parentId
  if (parentId === 0) {
    breadcrumbs.value = []
  } else {
    const idx = breadcrumbs.value.findIndex((b) => b.id === parentId)
    if (idx >= 0) breadcrumbs.value = breadcrumbs.value.slice(0, idx + 1)
  }
  loadFiles()
}

const handleDblClick = (row) => {
  if (!row.is_dir) return
  breadcrumbs.value.push({ id: row.id, name: row.name })
  currentParentId.value = row.id
  loadFiles()
}

const handleNewFolder = async () => {
  try {
    const { value } = await ElMessageBox.prompt('', '新建文件夹', {
      confirmButtonText: '创建',
      cancelButtonText: '取消',
      inputPlaceholder: '请输入文件夹名称',
      inputPattern: /^.{1,256}$/,
      inputErrorMessage: '名称不能为空',
    })
    await mkdir({ parent_id: currentParentId.value, name: value })
    ElMessage.success('创建成功')
    loadFiles()
  } catch {}
}

const handleMore = (cmd, file) => {
  if (cmd === 'rename') handleRename(file)
  else if (cmd === 'move') handleMove(file)
  else if (cmd === 'delete') handleDelete(file)
}

const handleRename = async (row) => {
  try {
    const { value } = await ElMessageBox.prompt('', '重命名', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputValue: row.name,
    })
    await renameFile({ id: row.id, name: value })
    ElMessage.success('重命名成功')
    loadFiles()
  } catch {}
}

const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm(`确定删除「${row.name}」吗？删除后可在回收站恢复。`, '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
      confirmButtonClass: 'el-button--danger',
    })
    await deleteFile(row.id)
    ElMessage.success('已移至回收站')
    loadFiles()
    userStore.fetchUserInfo()
  } catch {}
}

const handleDownload = (row) => {
  const url = getDownloadUrl(row.id)
  if (url === '#') return // mock 模式
  const token = localStorage.getItem('token')
  fetch(url, { headers: { Authorization: `Bearer ${token}` } })
    .then((res) => {
      if (!res.ok) throw new Error(`下载失败 (${res.status})`)
      return res.blob()
    })
    .then((blob) => {
      ElMessage.success('开始下载: ' + row.name)
      const a = document.createElement('a')
      a.href = URL.createObjectURL(blob)
      a.download = row.name
      a.click()
      URL.revokeObjectURL(a.href)
    })
    .catch((err) => {
      ElMessage.error(err.message || '下载失败')
    })
}

// 上传
const triggerUpload = () => fileInputRef.value?.click()

const onFilesSelected = async (e) => {
  const files = Array.from(e.target.files || [])
  if (!files.length) return
  e.target.value = ''

  const newTasks = files.map((f) => ({
    name: f.name,
    progress: 0,
    status: '',
    statusText: '等待中',
  }))
  uploadTasks.value.push(...newTasks)
  uploadPanelExpanded.value = true

  const startIdx = uploadTasks.value.length - files.length
  for (let i = 0; i < files.length; i++) {
    const file = files[i]
    const task = uploadTasks.value[startIdx + i]
    task.statusText = '上传中'
    try {
      const result = await chunkUpload(file, currentParentId.value, (percent) => {
        if (percent === -1) {
          task.statusText = '计算校验...'
          task.progress = 0
        } else {
          task.progress = percent
          task.statusText = percent >= 100 ? '完成' : `${percent}%`
        }
      })
      task.status = 'success'
      task.statusText = result.instant ? '秒传' : '完成'
      task.progress = 100
    } catch (err) {
      task.status = 'exception'
      task.statusText = '失败'
      ElMessage.error(`${file.name} 上传失败: ${err.message || '未知错误'}`)
    }
    // MINOR-26 — 每个文件完成后立即刷新列表
    loadFiles()
    userStore.fetchUserInfo()
  }
}

// MINOR-25 — 清除已完成/失败的任务
const clearCompletedTasks = () => {
  uploadTasks.value = uploadTasks.value.filter(
    (t) => t.status !== 'success' && t.status !== 'exception'
  )
}

// 分享
const handleShare = (row) => {
  shareForm.value = { user_file_id: row.id, expire_days: 7, max_views: 0, has_pwd: true }
  shareFileName.value = row.name
  shareResult.value = null
  showShareDialog.value = true
}

const confirmShare = async () => {
  const res = await createShare(shareForm.value)
  shareResult.value = res.data
}

const copyShareLink = () => {
  const text = shareResult.value.extract_pwd
    ? `链接: ${shareResultUrl.value} 提取码: ${shareResult.value.extract_pwd}`
    : shareResultUrl.value
  navigator.clipboard.writeText(text)
  ElMessage.success('已复制到剪贴板')
}

// 移动
const handleMove = async (row) => {
  moveFileId.value = row.id
  const res = await getFileTree()
  folderTree.value = [{ id: 0, name: '全部文件', children: res.data || [] }]
  showMoveDialog.value = true
}
const handleTreeClick = (data) => { moveTargetId.value = data.id }
const confirmMove = async () => {
  await moveFile({ id: moveFileId.value, new_parent_id: moveTargetId.value })
  showMoveDialog.value = false
  ElMessage.success('移动成功')
  loadFiles()
}

onMounted(() => {
  loadFiles()
  // Layout 侧边栏上传按钮通过 ?upload=1 触发文件选择
  if (route.query.upload === '1') {
    router.replace({ path: '/files' })
    fileInputRef.value?.click()
  }
})

watch(() => route.query.upload, (val) => {
  if (val === '1') {
    router.replace({ path: '/files' })
    fileInputRef.value?.click()
  }
})
</script>

<style scoped>
.files-page {
  height: 100%; display: flex; flex-direction: column;
  padding: 0; position: relative;
}

/* Header */
.page-header {
  display: flex; align-items: center; justify-content: space-between;
  padding: 16px 24px; border-bottom: 1px solid var(--border);
  flex-shrink: 0; background: var(--bg-white);
}
.breadcrumb-bar { display: flex; align-items: center; gap: 4px; }
.breadcrumb-item {
  font-size: 14px; color: var(--text-secondary); cursor: pointer;
  padding: 4px 8px; border-radius: 4px; transition: all 0.15s;
  display: flex; align-items: center; gap: 4px;
}
.breadcrumb-item:hover { color: var(--primary); background: var(--primary-light); }
.breadcrumb-item:last-child { color: var(--text-primary); font-weight: 500; }
.breadcrumb-sep { color: var(--text-placeholder); }
.actions { display: flex; gap: 8px; }
.action-btn { border-radius: 8px; font-size: 13px; }

/* File table */
.file-list-wrap { flex: 1; overflow: auto; padding: 0; }
.file-table { width: 100%; border-collapse: collapse; }
.file-table thead { position: sticky; top: 0; z-index: 2; }
.file-table th {
  padding: 10px 16px; text-align: left;
  font-size: 12px; font-weight: 500; color: var(--text-secondary);
  background: var(--bg); border-bottom: 1px solid var(--border);
  white-space: nowrap;
}
.file-table td {
  padding: 0 16px; height: 52px;
  border-bottom: 1px solid #f2f3f5;
  font-size: 14px; color: var(--text-regular);
}
.file-row { transition: background 0.1s; cursor: default; }
.file-row:hover { background: #f7f8fc; }
.file-row:hover .row-actions { opacity: 1; }

.col-name { min-width: 300px; }
.col-size { width: 100px; }
.col-time { width: 170px; }
.col-actions { width: 120px; text-align: right; }

.file-name-cell { display: flex; align-items: center; gap: 12px; }
.file-icon {
  width: 36px; height: 36px; border-radius: 8px;
  display: flex; align-items: center; justify-content: center;
  background: #f2f3f5; color: var(--text-secondary); flex-shrink: 0;
}
.file-icon.is-dir { background: #fff8e1; color: var(--folder-color); }
.file-name-text {
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  color: var(--text-primary); font-size: 14px;
}
.file-row:hover .file-name-text { color: var(--primary); }

.row-actions {
  display: flex; align-items: center; justify-content: flex-end;
  gap: 2px; opacity: 0; transition: opacity 0.15s;
}
.icon-btn {
  width: 32px; height: 32px; border: none; background: none;
  border-radius: 6px; cursor: pointer; color: var(--text-secondary);
  display: flex; align-items: center; justify-content: center;
  transition: all 0.15s;
}
.icon-btn:hover { background: var(--primary-light); color: var(--primary); }

/* Empty */
.empty-state {
  display: flex; flex-direction: column; align-items: center;
  justify-content: center; height: 400px; gap: 8px;
}
.empty-state p { font-size: 16px; color: var(--text-secondary); margin-top: 8px; }
.empty-state span { font-size: 13px; color: var(--text-placeholder); }

/* Upload panel */
.upload-panel {
  position: fixed; bottom: 0; right: 24px;
  width: 380px; background: var(--bg-white);
  border-radius: var(--radius-lg) var(--radius-lg) 0 0;
  box-shadow: 0 -4px 20px rgba(0,0,0,0.1);
  z-index: 100; overflow: hidden;
}
.upload-panel-header {
  display: flex; align-items: center; justify-content: space-between;
  padding: 12px 16px; background: var(--bg);
  font-size: 13px; font-weight: 500; color: var(--text-primary);
  cursor: pointer; user-select: none;
}
.upload-panel-body { max-height: 240px; overflow: auto; }
.upload-task {
  display: flex; align-items: center; gap: 10px;
  padding: 10px 16px; border-bottom: 1px solid #f2f3f5;
}
.upload-task-icon { flex-shrink: 0; }
.upload-task-info { flex: 1; min-width: 0; }
.upload-task-name {
  font-size: 13px; color: var(--text-primary);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  margin-bottom: 4px;
}
.upload-task-status {
  font-size: 12px; color: var(--text-secondary); flex-shrink: 0; width: 50px; text-align: right;
}
.upload-task-status.success { color: #67c23a; }
.upload-task-status.exception { color: #f56c6c; }

/* Share dialog */
.share-dialog-body { }
.share-file-info {
  display: flex; align-items: center; gap: 8px;
  padding: 12px 16px; background: var(--bg); border-radius: 8px;
  margin-bottom: 20px; font-size: 14px; color: var(--text-primary);
}
.share-form :deep(.el-form-item__label) { font-size: 13px; color: var(--text-secondary); }
.share-result-card {
  background: var(--bg); border-radius: 8px; padding: 16px; margin-top: 16px;
}
.share-result-row {
  display: flex; align-items: center; gap: 8px; margin-bottom: 8px;
}
.share-result-label { font-size: 12px; color: var(--text-secondary); width: 40px; flex-shrink: 0; }
.share-result-value {
  font-size: 13px; color: var(--text-primary); background: #fff;
  padding: 4px 10px; border-radius: 4px; border: 1px solid var(--border);
  flex: 1; word-break: break-all;
}
.share-result-value.pwd { flex: none; font-weight: 600; color: var(--primary); letter-spacing: 2px; }

/* Move tree */
.move-tree { border: 1px solid var(--border); border-radius: 8px; padding: 8px; max-height: 300px; overflow: auto; }
.tree-node { display: flex; align-items: center; gap: 8px; font-size: 14px; }

/* Transitions */
.slide-up-enter-active, .slide-up-leave-active { transition: transform 0.3s ease; }
.slide-up-enter-from, .slide-up-leave-to { transform: translateY(100%); }
</style>
