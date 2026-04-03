/**
 * 真实后端 API — 所有请求走 axios → Go 后端
 */
import http from './http'

// ========== 用户 ==========
export const userRegister = (data) => http.post('/user/register', data)
export const userLogin = (data) => http.post('/user/login', data)
export const getUserInfo = () => http.get('/user/info')

// ========== 文件管理 ==========
export const listFiles = (parentId = 0) =>
  http.get('/file/list', { params: { parent_id: parentId } })
export const getFileTree = () => http.get('/file/tree')
export const mkdir = (data) => http.post('/file/mkdir', data)
export const renameFile = (data) => http.put('/file/rename', data)
export const moveFile = (data) => http.put('/file/move', data)
export const deleteFile = (id) => http.delete(`/file/${id}`)

// ========== 上传 ==========
export const simpleUpload = (formData, onProgress) =>
  http.post('/file/upload/simple', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: onProgress,
  })
export const instantUpload = (data) => http.post('/file/instant-upload', data)
export const initChunkUpload = (data) => http.post('/file/upload/init', data)
export const uploadChunk = (formData) =>
  http.post('/file/upload/chunk', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
    timeout: 60000,
  })
export const getUploadProgress = (uploadId) =>
  http.get('/file/upload/progress', { params: { upload_id: uploadId } })
export const getUploadStatus = (uploadId) =>
  http.get('/file/upload/status', { params: { upload_id: uploadId } })

// ========== 下载 ==========
export const getDownloadUrl = (id) => `/api/file/download/${id}`

// ========== 分享 ==========
export const createShare = (data) => http.post('/share/create', data)
export const accessShare = (data) => http.post('/share/access', data)
export const listShares = () => http.get('/share/list')
export const cancelShare = (id) => http.delete(`/share/${id}`)
