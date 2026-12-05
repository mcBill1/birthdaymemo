<script setup lang="ts">
import { computed } from 'vue'
import { useI18nStore, LANGUAGE_STORAGE_KEY } from '@/stores/i18n'
import AppSelect from '@/components/AppSelect.vue'

const i18n = useI18nStore()

const langOptions = computed(() => i18n.available.map((l) => ({ value: l.code, label: l.name })))

async function onChange(code: string | number) {
  const next = String(code)
  if (!next || next === i18n.lang) return
  await i18n.load(next)
  // 未登录时没有用户配置可写，先在本地记住选择
  try {
    localStorage.setItem(LANGUAGE_STORAGE_KEY, next)
  } catch {
    // 隐私模式下 localStorage 可能不可用，忽略即可
  }
}
</script>

<template>
  <div class="lang-switcher">
    <span class="lang-label">Language</span>
    <AppSelect
      :model-value="i18n.lang"
      :options="langOptions"
      size="sm"
      align="right"
      trigger-class="lang-trigger"
      @change="onChange"
    />
  </div>
</template>

<style scoped>
.lang-switcher {
  position: fixed;
  top: 14px;
  right: 14px;
  z-index: 20;
  display: flex;
  align-items: center;
  gap: 8px;
}
.lang-label {
  font-size: 13px;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.95);
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.25);
  letter-spacing: 0.02em;
}
.lang-switcher :deep(.app-select) {
  width: 128px;
}
.lang-switcher :deep(.lang-trigger) {
  background: rgba(255, 255, 255, 0.92);
  border-color: rgba(255, 255, 255, 0.55);
  color: #1f2430;
  min-width: 96px;
}
</style>
