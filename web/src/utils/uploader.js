import SparkMD5 from 'spark-md5'
import { instantUpload, initChunkUpload, uploadChunk, getUploadProgress, getUploadStatus } from '@/api'

const DEFAULT_CHUNK_SIZE = 5 * 1024 * 1024 // 5MB，与服务端默认值一致

/**
 * 计算文件MD5（分片读取，大文件友好）
 * @param {File} file
 * @param {number} chunkSize - 切片大小，应与服务端 chunk_size 一致
 */
export function calcFileMD5(file, chunkSize = DEFAULT_CHUNK_SIZE) {
  return new Promise((resolve, reject) => {
    const spark = new SparkMD5.ArrayBuffer()
    const reader = new FileReader()
    const chunks = Math.ceil(file.size / chunkSize)
    let current = 0

    reader.onload = (e) => {
      spark.append(e.target.result)
      current++
      if (current < chunks) {
        loadNext()
      } else {
        resolve(spark.end())
      }
    }
    reader.onerror = reject

    function loadNext() {
      const start = current * chunkSize
      const end = Math.min(start + chunkSize, file.size)
      reader.readAsArrayBuffer(file.slice(start, end))
    }
    loadNext()
  })
}

/**
 * 分片上传主流程
 * @param {File} file
 * @param {number} parentId
 * @param {Function} onProgress - (percent) => void
 * @returns {Promise}
 */
export async function chunkUpload(file, parentId, onProgress) {
  // 1. 先用默认 chunk_size 计算 MD5（用于秒传探测）
  onProgress?.(-1)
  const hash = await calcFileMD5(file, DEFAULT_CHUNK_SIZE)

  // 2. 尝试秒传
  const instantRes = await instantUpload({
    hash,
    file_name: file.name,
    file_size: file.size,
    parent_id: parentId,
  })
  if (instantRes.data.instant) {
    onProgress?.(100)
    return { instant: true, file: instantRes.data.file }
  }

  // 3. 初始化分片上传，获取服务端实际 chunk_size
  const initRes = await initChunkUpload({
    file_name: file.name,
    file_size: file.size,
    file_hash: hash,
    parent_id: parentId,
  })
  const { upload_id, chunk_size, chunk_count, uploaded_chunks } = initRes.data

  // M7 — 如果服务端 chunk_size 与本地默认值不同，重新计算 MD5
  let finalHash = hash
  if (chunk_size !== DEFAULT_CHUNK_SIZE) {
    onProgress?.(-1)
    finalHash = await calcFileMD5(file, chunk_size)
    // 用新 hash 重新初始化（放弃刚才的 uploadID）
    const reinitRes = await initChunkUpload({
      file_name: file.name,
      file_size: file.size,
      file_hash: finalHash,
      parent_id: parentId,
    })
    // 重新赋值（解构到同名变量不方便，用新变量）
    return await _doChunkUpload(file, reinitRes.data, onProgress)
  }

  const uploadedSet = new Set(uploaded_chunks || [])
  return await _doChunkUpload(file, { upload_id, chunk_size, chunk_count, uploaded_chunks: [...uploadedSet] }, onProgress)
}

/**
 * 执行实际的分片上传 + 轮询合并
 */
async function _doChunkUpload(file, initData, onProgress) {
  const { upload_id, chunk_size, chunk_count, uploaded_chunks } = initData
  const uploadedSet = new Set(uploaded_chunks || [])

  let completed = uploadedSet.size
  for (let i = 0; i < chunk_count; i++) {
    if (uploadedSet.has(i)) continue

    const start = i * chunk_size
    const end = Math.min(start + chunk_size, file.size)
    const blob = file.slice(start, end)

    const formData = new FormData()
    formData.append('upload_id', upload_id)
    formData.append('chunk_index', i)
    formData.append('chunk', blob)

    await uploadChunk(formData)
    completed++
    onProgress?.(Math.round((completed / chunk_count) * 95))
  }

  // 等待后端异步合并完成（最多等 60 秒）
  onProgress?.(95)
  for (let i = 0; i < 60; i++) {
    await new Promise((r) => setTimeout(r, 1000))
    const statusRes = await getUploadStatus(upload_id)
    const s = statusRes.data.status
    if (s === 'done') {
      onProgress?.(100)
      return { instant: false, uploadId: upload_id }
    }
    if (s === 'failed') throw new Error('文件合并失败，请重试')
    if (s === 'not_found') throw new Error('上传任务不存在，请重试')
  }
  throw new Error('文件合并超时，请刷新后重试')
}
