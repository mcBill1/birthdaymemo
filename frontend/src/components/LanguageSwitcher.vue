<script setup lang="ts">
import { useI18nStore, LANGUAGE_STORAGE_KEY } from '@/stores/i18n'

const i18n = useI18nStore()
const t = i18n.t

async function onChange(event: Event) {
  const code = (event.target as HTMLSelectElement).value
  if (!code || code === i18n.lang) return
  await i18n.load(code)
  // 未登录时没有用户配置可写，先在本地记住选择
  try {
    localStorage.setItem(LANGUAGE_STORAGE_KEY, code)
  } catch {
    // 隐私模式下 localStorage 可能不可用，忽略即可
  }
}
</script>

<template>
  <div class="lang-switcher">
    <select
      :value="i18n.lang"
      :aria-label="t('settings.language')"
      :title="t('settings.language')"
      @change="onChange"
    >
      <option v-for="l in i18n.available" :key="l.code" :value="l.code">{{ l.name }}</option>
    </select>
  </div>
</template>

<style scoped>
.lang-switcher {
  position: fixed;
  top: 14px;
  right: 14px;
  z-index: 20;
}
.lang-switcher select {
  padding: 4px 8px;
  font-size: 13px;
  border-radius: var(--radius-sm);
  border: 1px solid rgba(255, 255, 255, 0.5);
  background: rgba(255, 255, 255, 0.9);
  color: #333;
  cursor: pointer;
}
</style>
