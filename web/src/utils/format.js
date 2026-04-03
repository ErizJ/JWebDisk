/**
 * 格式化文件大小
 */
export function formatSize(bytes) {
  if (!bytes || bytes === 0) return '-'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  let size = bytes
  while (size >= 1024 && i < units.length - 1) {
    size /= 1024
    i++
  }
  return `${size.toFixed(i > 0 ? 1 : 0)} ${units[i]}`
}

/**
 * 格式化时间
 */
export function formatTime(str) {
  if (!str) return '-'
  const d = new Date(str)
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function pad(n) {
  return n < 10 ? '0' + n : '' + n
}

/**
 * 根据文件名获取图标
 */
export function getFileIcon(name, isDir) {
  if (isDir) return 'Folder'
  const ext = name.split('.').pop()?.toLowerCase()
  const map = {
    pdf: 'Document', doc: 'Document', docx: 'Document', txt: 'Document',
    xls: 'Grid', xlsx: 'Grid', csv: 'Grid',
    ppt: 'Monitor', pptx: 'Monitor',
    jpg: 'Picture', jpeg: 'Picture', png: 'Picture', gif: 'Picture', svg: 'Picture', webp: 'Picture',
    mp4: 'VideoCamera', avi: 'VideoCamera', mov: 'VideoCamera', mkv: 'VideoCamera',
    mp3: 'Headset', wav: 'Headset', flac: 'Headset',
    zip: 'Box', rar: 'Box', '7z': 'Box', tar: 'Box', gz: 'Box',
    js: 'Cpu', ts: 'Cpu', go: 'Cpu', py: 'Cpu', java: 'Cpu', c: 'Cpu', cpp: 'Cpu',
  }
  return map[ext] || 'Document'
}
