// Mock 数据 - 模拟真实网盘内容
const now = new Date().toISOString()
const day = (n) => new Date(Date.now() - n * 86400000).toISOString()

export const mockUser = {
  id: 1,
  username: 'demo',
  email: 'demo@cloudpan.com',
  avatar: '',
  total_space: 10737418240, // 10GB
  used_space: 3865470566,   // ~3.6GB
  status: 1,
  created_at: day(30),
  updated_at: now,
}

// 文件池 - parentID => files[]
let fileIdCounter = 100
export const mockFiles = {
  0: [
    { id: 1, user_id: 1, parent_id: 0, file_id: 0, name: '工作文档', is_dir: true, size: 0, path: '/工作文档', created_at: day(20), updated_at: day(2) },
    { id: 2, user_id: 1, parent_id: 0, file_id: 0, name: '照片', is_dir: true, size: 0, path: '/照片', created_at: day(15), updated_at: day(1) },
    { id: 3, user_id: 1, parent_id: 0, file_id: 0, name: '视频', is_dir: true, size: 0, path: '/视频', created_at: day(10), updated_at: day(3) },
    { id: 4, user_id: 1, parent_id: 0, file_id: 0, name: '音乐', is_dir: true, size: 0, path: '/音乐', created_at: day(10), updated_at: day(5) },
    { id: 5, user_id: 1, parent_id: 0, file_id: 0, name: '备份', is_dir: true, size: 0, path: '/备份', created_at: day(8), updated_at: day(4) },
    { id: 10, user_id: 1, parent_id: 0, file_id: 101, name: '项目需求文档v2.pdf', is_dir: false, size: 2458624, path: '/项目需求文档v2.pdf', created_at: day(5), updated_at: day(1) },
    { id: 11, user_id: 1, parent_id: 0, file_id: 102, name: '2024年度总结.docx', is_dir: false, size: 1536000, path: '/2024年度总结.docx', created_at: day(3), updated_at: day(1) },
    { id: 12, user_id: 1, parent_id: 0, file_id: 103, name: '系统架构图.png', is_dir: false, size: 4823040, path: '/系统架构图.png', created_at: day(2), updated_at: day(2) },
    { id: 13, user_id: 1, parent_id: 0, file_id: 104, name: 'README.md', is_dir: false, size: 8192, path: '/README.md', created_at: day(1), updated_at: day(1) },
    { id: 14, user_id: 1, parent_id: 0, file_id: 105, name: 'database_backup.sql.gz', is_dir: false, size: 52428800, path: '/database_backup.sql.gz', created_at: day(1), updated_at: day(1) },
  ],
  1: [
    { id: 20, user_id: 1, parent_id: 1, file_id: 0, name: '合同模板', is_dir: true, size: 0, path: '/工作文档/合同模板', created_at: day(18), updated_at: day(5) },
    { id: 21, user_id: 1, parent_id: 1, file_id: 201, name: '周报-第12周.xlsx', is_dir: false, size: 245760, path: '/工作文档/周报-第12周.xlsx', created_at: day(3), updated_at: day(3) },
    { id: 22, user_id: 1, parent_id: 1, file_id: 202, name: '会议纪要0325.docx', is_dir: false, size: 184320, path: '/工作文档/会议纪要0325.docx', created_at: day(5), updated_at: day(5) },
    { id: 23, user_id: 1, parent_id: 1, file_id: 203, name: 'API接口文档.pdf', is_dir: false, size: 3145728, path: '/工作文档/API接口文档.pdf', created_at: day(7), updated_at: day(2) },
    { id: 24, user_id: 1, parent_id: 1, file_id: 204, name: '产品原型v3.rp', is_dir: false, size: 15728640, path: '/工作文档/产品原型v3.rp', created_at: day(4), updated_at: day(4) },
  ],
  2: [
    { id: 30, user_id: 1, parent_id: 2, file_id: 301, name: '风景_001.jpg', is_dir: false, size: 5242880, path: '/照片/风景_001.jpg', created_at: day(10), updated_at: day(10) },
    { id: 31, user_id: 1, parent_id: 2, file_id: 302, name: '风景_002.jpg', is_dir: false, size: 4718592, path: '/照片/风景_002.jpg', created_at: day(10), updated_at: day(10) },
    { id: 32, user_id: 1, parent_id: 2, file_id: 303, name: '团建合影.png', is_dir: false, size: 8388608, path: '/照片/团建合影.png', created_at: day(6), updated_at: day(6) },
    { id: 33, user_id: 1, parent_id: 2, file_id: 304, name: 'screenshot_2024.png', is_dir: false, size: 1048576, path: '/照片/screenshot_2024.png', created_at: day(2), updated_at: day(2) },
  ],
  3: [
    { id: 40, user_id: 1, parent_id: 3, file_id: 401, name: '产品演示.mp4', is_dir: false, size: 524288000, path: '/视频/产品演示.mp4', created_at: day(8), updated_at: day(8) },
    { id: 41, user_id: 1, parent_id: 3, file_id: 402, name: '技术分享录屏.mp4', is_dir: false, size: 314572800, path: '/视频/技术分享录屏.mp4', created_at: day(5), updated_at: day(5) },
  ],
  4: [
    { id: 50, user_id: 1, parent_id: 4, file_id: 501, name: '轻音乐合集.mp3', is_dir: false, size: 10485760, path: '/音乐/轻音乐合集.mp3', created_at: day(12), updated_at: day(12) },
    { id: 51, user_id: 1, parent_id: 4, file_id: 502, name: 'podcast_ep23.mp3', is_dir: false, size: 25165824, path: '/音乐/podcast_ep23.mp3', created_at: day(3), updated_at: day(3) },
  ],
  5: [
    { id: 60, user_id: 1, parent_id: 5, file_id: 601, name: 'project_backup_20240301.zip', is_dir: false, size: 209715200, path: '/备份/project_backup_20240301.zip', created_at: day(6), updated_at: day(6) },
    { id: 61, user_id: 1, parent_id: 5, file_id: 602, name: 'photos_2023.tar.gz', is_dir: false, size: 1073741824, path: '/备份/photos_2023.tar.gz', created_at: day(20), updated_at: day(20) },
  ],
  20: [
    { id: 70, user_id: 1, parent_id: 20, file_id: 701, name: '劳动合同模板.docx', is_dir: false, size: 102400, path: '/工作文档/合同模板/劳动合同模板.docx', created_at: day(15), updated_at: day(15) },
    { id: 71, user_id: 1, parent_id: 20, file_id: 702, name: '保密协议.pdf', is_dir: false, size: 256000, path: '/工作文档/合同模板/保密协议.pdf', created_at: day(15), updated_at: day(15) },
  ],
}

export const mockShares = [
  { id: 1, user_id: 1, user_file_id: 10, share_code: 'a1b2c3d4e5f6', extract_pwd: 'x8k2', expire_at: new Date(Date.now() + 7 * 86400000).toISOString(), max_views: 100, view_count: 23, status: 1, created_at: day(2), file_name: '项目需求文档v2.pdf' },
  { id: 2, user_id: 1, user_file_id: 12, share_code: 'f7e8d9c0b1a2', extract_pwd: '', expire_at: null, max_views: 0, view_count: 56, status: 1, created_at: day(5), file_name: '系统架构图.png' },
  { id: 3, user_id: 1, user_file_id: 1, share_code: 'h3i4j5k6l7m8', extract_pwd: 'ab12', expire_at: new Date(Date.now() + 30 * 86400000).toISOString(), max_views: 50, view_count: 8, status: 1, created_at: day(1), file_name: '工作文档' },
]

export function getNextFileId() {
  return ++fileIdCounter
}
