<template>
  <router-view />
</template>

<style>
:root {
  --primary: #637dff;
  --primary-light: #eef1ff;
  --primary-hover: #4f6af0;
  --bg: #f7f8fc;
  --bg-white: #ffffff;
  --border: #ebeef5;
  --text-primary: #1d2129;
  --text-regular: #4e5969;
  --text-secondary: #86909c;
  --text-placeholder: #c9cdd4;
  --shadow-sm: 0 1px 2px rgba(0,0,0,0.04);
  --shadow-md: 0 4px 12px rgba(0,0,0,0.06);
  --radius: 8px;
  --radius-lg: 12px;
  --sidebar-width: 220px;
  --header-height: 60px;
  --folder-color: #ffca28;
}

* { margin: 0; padding: 0; box-sizing: border-box; }
html, body, #app {
  height: 100%;
  font-family: -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Hiragino Sans GB',
    'Microsoft YaHei', 'Segoe UI', Roboto, sans-serif;
  color: var(--text-primary);
  background: var(--bg);
  -webkit-font-smoothing: antialiased;
}

/* Element Plus 覆盖 */
.el-button--primary {
  --el-button-bg-color: var(--primary);
  --el-button-border-color: var(--primary);
  --el-button-hover-bg-color: var(--primary-hover);
  --el-button-hover-border-color: var(--primary-hover);
}
.el-menu-item.is-active {
  color: var(--primary) !important;
  background: var(--primary-light) !important;
}
.el-table th.el-table__cell {
  background: var(--bg) !important;
  color: var(--text-secondary) !important;
  font-weight: 500 !important;
  font-size: 13px !important;
}
.el-table td.el-table__cell { font-size: 14px; }
.el-dialog { border-radius: var(--radius-lg) !important; }
.el-dialog__header { padding: 20px 24px 12px !important; }
.el-dialog__body { padding: 12px 24px 20px !important; }
</style>
