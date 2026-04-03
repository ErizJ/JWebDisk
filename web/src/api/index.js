/**
 * API 统一出口
 *
 * 切换方式（三选一，互不冲突）：
 *   1. 环境变量：.env.development / .env.production 中设置 VITE_USE_MOCK
 *   2. 命令行：  npm run dev:mock  或  npm run dev:real
 *   3. 手动：    改下面的 import 来源
 *
 * Vite 会在编译时把 import.meta.env.VITE_USE_MOCK 替换为字面量，
 * 未命中的分支会被 tree-shake 掉，生产包不会包含 mock 代码。
 */

import * as mockApi from '@/mock/index.js'
import * as realApi from './real.js'

const useMock = import.meta.env.VITE_USE_MOCK === 'true'
const api = useMock ? mockApi : realApi

// 启动时打印当前模式，方便确认
if (import.meta.env.DEV) {
  console.log(`%c[CloudPan] API 模式: ${useMock ? '🟡 Mock' : '🟢 Real'}`, 'font-weight:bold;font-size:13px')
}

export const userRegister    = api.userRegister
export const userLogin       = api.userLogin
export const getUserInfo     = api.getUserInfo
export const listFiles       = api.listFiles
export const getFileTree     = api.getFileTree
export const mkdir           = api.mkdir
export const renameFile      = api.renameFile
export const moveFile        = api.moveFile
export const deleteFile      = api.deleteFile
export const simpleUpload    = api.simpleUpload
export const instantUpload   = api.instantUpload
export const initChunkUpload = api.initChunkUpload
export const uploadChunk     = api.uploadChunk
export const getUploadProgress = api.getUploadProgress
export const getUploadStatus = api.getUploadStatus
export const createShare     = api.createShare
export const accessShare     = api.accessShare
export const listShares      = api.listShares
export const cancelShare     = api.cancelShare
export const getDownloadUrl  = api.getDownloadUrl
