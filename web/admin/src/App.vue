<template>
  <router-view />
</template>

<script setup lang="ts">
</script>

<style>
:root {
  /* 主色 - 飞书蓝 */
  --color-primary: #3370ff;
  --color-primary-light: #5a8fff;
  --color-primary-lighter: #85a8ff;
  --color-primary-bg: #eef3ff;
  --color-primary-dark: #2860e1;

  /* 语义色 */
  --color-success: #34a853;
  --color-warning: #e8850c;
  --color-danger: #e54b4b;
  --color-info: #8f959e;

  /* 文字 */
  --text-primary: #1f2329;
  --text-regular: #646a73;
  --text-secondary: #8f959e;
  --text-placeholder: #b0b4ba;

  /* 背景 */
  --bg-page: #f7f8fa;
  --bg-card: #fff;
  --bg-header: #1f2329;

  /* 边框 */
  --border-color: #d9dce1;
  --border-light: #e5e6e8;

  /* Element Plus 主题覆盖 */
  --el-color-primary: #3370ff;
  --el-color-primary-light-3: #5a8fff;
  --el-color-primary-light-5: #85a8ff;
  --el-color-primary-light-7: #b3cbff;
  --el-color-primary-light-8: #d6e4ff;
  --el-color-primary-light-9: #eef3ff;
  --el-color-primary-dark-2: #2860e1;
  --el-color-success: #34a853;
  --el-color-warning: #e8850c;
  --el-color-danger: #e54b4b;
  --el-border-radius-base: 8px;
  --el-border-radius-small: 6px;
  --el-border-radius-round: 20px;
}

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: 'PingFang SC', '苹方', -apple-system, BlinkMacSystemFont,
    'Segoe UI', Roboto, 'Hiragino Sans GB', 'Microsoft YaHei', '微软雅黑',
    Arial, sans-serif;
  color: var(--text-primary);
  background-color: var(--bg-page);
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}
</style>
