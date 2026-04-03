/**
 * Mock API - 直接替换 api/index.js 的所有导出函数
 * 无需拦截 axios，干净可靠
 */
import { mockUser, mockFiles, mockShares, getNextFileId } from './data'

const delay = (ms = 300) => new Promise((r) => setTimeout(r, ms + Math.random() * 200))
const ok = (data) => ({ code: 0, msg: 'success', data })
const fail = (code, msg) => Promise.reject({ response: { data: { code, msg } } })

// ========== 用户 ==========
export const userRegister = async () => { await delay(); return ok(null) }

export const userLogin = async (data) => {
  await delay(500)
  if (!data.username || !data.password) throw new Error('用户名或密码错误')
  localStorage.setItem('mock_username', data.username)
  return ok({
    token: 'mock-jwt-token-' + Date.now(),
    user_info: { ...mockUser, username: data.username },
  })
}

export const getUserInfo = async () => {
  await delay(200)
  const username = localStorage.getItem('mock_username') || 'demo'
  return ok({ ...mockUser, username })
}

// ========== 文件 ==========
export const listFiles = async (parentId = 0) => {
  await delay(250)
  return ok(mockFiles[parentId] || [])
}

export const getFileTree = async () => {
  await delay(200)
  const allDirs = []
  for (const files of Object.values(mockFiles)) {
    for (const f of files) {
      if (f.is_dir) allDirs.push(f)
    }
  }
  function buildTree(pid) {
    return allDirs
      .filter((d) => d.parent_id === pid)
      .map((d) => ({ id: d.id, name: d.name, path: d.path, children: buildTree(d.id) }))
  }
  return ok(buildTree(0))
}

export const mkdir = async (data) => {
  await delay(300)
  const parentId = data.parent_id || 0
  if (!mockFiles[parentId]) mockFiles[parentId] = []
  const exists = mockFiles[parentId].some((f) => f.name === data.name && f.is_dir)
  if (exists) throw new Error('同名文件夹已存在')

  const newDir = {
    id: getNextFileId(),
    user_id: 1, parent_id: parentId, file_id: 0,
    name: data.name, is_dir: true, size: 0,
    path: '/' + data.name,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  }
  mockFiles[parentId].push(newDir)
  mockFiles[newDir.id] = []
  return ok(newDir)
}

export const renameFile = async (data) => {
  await delay(200)
  for (const files of Object.values(mockFiles)) {
    const f = files.find((f) => f.id === data.id)
    if (f) { f.name = data.name; f.updated_at = new Date().toISOString(); break }
  }
  return ok(null)
}

export const moveFile = async (data) => {
  await delay(300)
  let moved = null
  for (const files of Object.values(mockFiles)) {
    const idx = files.findIndex((f) => f.id === data.id)
    if (idx >= 0) { moved = files.splice(idx, 1)[0]; break }
  }
  if (moved) {
    moved.parent_id = data.new_parent_id
    if (!mockFiles[data.new_parent_id]) mockFiles[data.new_parent_id] = []
    mockFiles[data.new_parent_id].push(moved)
  }
  return ok(null)
}

export const deleteFile = async (id) => {
  await delay(200)
  for (const files of Object.values(mockFiles)) {
    const idx = files.findIndex((f) => f.id === id)
    if (idx >= 0) {
      const removed = files.splice(idx, 1)[0]
      if (!removed.is_dir) mockUser.used_space = Math.max(0, mockUser.used_space - removed.size)
      break
    }
  }
  return ok(null)
}

export const simpleUpload = async (formData) => {
  await delay(800)
  const file = formData.get('file')
  const parentId = parseInt(formData.get('parent_id') || '0')
  const newFile = {
    id: getNextFileId(), user_id: 1, parent_id: parentId,
    file_id: getNextFileId(),
    name: file?.name || 'uploaded_file',
    is_dir: false, size: file?.size || 1024,
    path: '/' + (file?.name || 'uploaded_file'),
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  }
  if (!mockFiles[parentId]) mockFiles[parentId] = []
  mockFiles[parentId].push(newFile)
  mockUser.used_space += newFile.size
  return ok(newFile)
}

// ========== 秒传 & 分片 ==========
export const instantUpload = async () => {
  await delay(200)
  return ok({ instant: false })
}

export const initChunkUpload = async (data) => {
  await delay(200)
  const chunkSize = 5 * 1024 * 1024
  return ok({
    upload_id: 'mock-upload-' + Date.now(),
    chunk_size: chunkSize,
    chunk_count: Math.ceil(data.file_size / chunkSize),
    uploaded_chunks: [],
  })
}

export const uploadChunk = async () => {
  await delay(80 + Math.random() * 150)
  return ok(null)
}

export const getUploadProgress = async () => {
  await delay(100)
  return ok({ upload_id: '', chunk_size: 5242880, chunk_count: 1, uploaded_chunks: [] })
}

export const getUploadStatus = async () => {
  await delay(100)
  return ok({ status: 'done' })
}

// ========== 分享 ==========
export const createShare = async (data) => {
  await delay(400)
  const code = Math.random().toString(36).substring(2, 14)
  const pwd = data.has_pwd ? Math.random().toString(36).substring(2, 6) : ''
  let expireAt = null
  if (data.expire_days > 0) expireAt = new Date(Date.now() + data.expire_days * 86400000).toISOString()

  mockShares.push({
    id: mockShares.length + 10,
    user_id: 1, user_file_id: data.user_file_id,
    share_code: code, extract_pwd: pwd,
    expire_at: expireAt, max_views: data.max_views || 0,
    view_count: 0, status: 1,
    created_at: new Date().toISOString(),
    file_name: '分享的文件',
  })
  return ok({ share_code: code, extract_pwd: pwd, expire_at: expireAt, share_url: '/s/' + code })
}

export const accessShare = async (data) => {
  await delay(300)
  const share = mockShares.find((s) => s.share_code === data.share_code && s.status === 1)
  if (!share) throw new Error('分享不存在或已取消')
  if (share.extract_pwd && share.extract_pwd !== data.extract_pwd) throw new Error('提取码错误')
  share.view_count++
  return ok({
    detail: {
      file_name: share.file_name || '分享文件',
      file_size: 2458624, is_dir: false,
      share_by: 'demo', expire_at: share.expire_at,
    },
    file_id: 101,
  })
}

export const listShares = async () => {
  await delay(300)
  return ok(mockShares.filter((s) => s.status === 1))
}

export const cancelShare = async (id) => {
  await delay(200)
  const share = mockShares.find((s) => s.id === id)
  if (share) share.status = 0
  return ok(null)
}

export const getDownloadUrl = (id) => '#'
