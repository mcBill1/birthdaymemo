<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'

interface SelectOption {
  value: string | number
  label: string
}

const props = withDefaults(
  defineProps<{
    modelValue: string | number | null | undefined
    options: SelectOption[]
    placeholder?: string
    disabled?: boolean
    triggerClass?: string
    size?: 'sm' | 'md'
    align?: 'left' | 'right'
  }>(),
  {
    placeholder: '',
    disabled: false,
    triggerClass: '',
    size: 'md',
    align: 'left',
  },
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: string | number): void
  (e: 'change', value: string | number): void
}>()

const open = ref(false)
const highlight = ref(-1)
const triggerEl = ref<HTMLElement | null>(null)
const popupStyle = ref<Record<string, string>>({})

const selectedIndex = computed(() =>
  props.options.findIndex((o) => String(o.value) === String(props.modelValue ?? '')),
)
const selectedLabel = computed(() => {
  const opt = props.options[selectedIndex.value]
  if (opt) return opt.label
  return props.placeholder || ''
})

function onDocumentPointerDown(event: PointerEvent) {
  const target = event.target as Node
  if (triggerEl.value?.contains(target)) return
  const popup = document.getElementById(popupId)
  if (popup?.contains(target)) return
  close()
}
// 下拉打开时无论焦点在哪，Esc 都要能关闭
function onDocumentKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape') return
  event.preventDefault()
  close()
  triggerEl.value?.focus()
}
function onKeydown(event: KeyboardEvent) {
  if (!open.value) {
    if (event.key === 'Enter' || event.key === ' ' || event.key === 'ArrowDown') {
      event.preventDefault()
      openMenu()
    }
    return
  }
  if (event.key === 'Escape') {
    event.preventDefault()
    close()
    triggerEl.value?.focus()
  } else if (event.key === 'ArrowDown') {
    event.preventDefault()
    highlight.value = Math.min(highlight.value + 1, props.options.length - 1)
    scrollHighlightIntoView()
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    highlight.value = Math.max(highlight.value - 1, 0)
    scrollHighlightIntoView()
  } else if (event.key === 'Enter') {
    event.preventDefault()
    if (highlight.value >= 0) select(props.options[highlight.value]!)
  } else if (event.key === 'Tab') {
    close()
  }
}

const popupId = `app-select-${Math.random().toString(36).slice(2, 9)}`

function positionPopup() {
  const el = triggerEl.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  const gap = 4
  const viewport = window.innerHeight
  const maxHeight = Math.min(280, viewport - 24)
  const spaceBelow = viewport - rect.bottom - gap
  const openUp = spaceBelow < 160 && rect.top > spaceBelow
  const width = Math.max(rect.width, 140)
  let left = props.align === 'right' ? rect.right - width : rect.left
  left = Math.max(8, Math.min(left, window.innerWidth - width - 8))
  popupStyle.value = {
    position: 'fixed',
    left: `${left}px`,
    width: `${width}px`,
    maxHeight: `${maxHeight}px`,
    ...(openUp ? { bottom: `${viewport - rect.top + gap}px` } : { top: `${rect.bottom + gap}px` }),
  }
}

function scrollHighlightIntoView() {
  nextTick(() => {
    const popup = document.getElementById(popupId)
    const item = popup?.querySelector<HTMLElement>(`[data-index="${highlight.value}"]`)
    item?.scrollIntoView({ block: 'nearest' })
  })
}

function openMenu() {
  if (props.disabled) return
  positionPopup()
  open.value = true
  highlight.value = selectedIndex.value >= 0 ? selectedIndex.value : 0
  scrollHighlightIntoView()
  document.addEventListener('pointerdown', onDocumentPointerDown, true)
  document.addEventListener('keydown', onDocumentKeydown, true)
  window.addEventListener('resize', positionPopup)
  window.addEventListener('scroll', close, true)
}

function close() {
  open.value = false
  document.removeEventListener('pointerdown', onDocumentPointerDown, true)
  document.removeEventListener('keydown', onDocumentKeydown, true)
  window.removeEventListener('resize', positionPopup)
  window.removeEventListener('scroll', close, true)
}

function toggle() {
  if (open.value) close()
  else openMenu()
}

function select(option: SelectOption) {
  close()
  if (String(option.value) !== String(props.modelValue ?? '')) {
    emit('update:modelValue', option.value)
    emit('change', option.value)
  } else {
    // 值没变也要触发一次 change，保持和原生 select 行为一致
    emit('change', option.value)
  }
  triggerEl.value?.focus()
}

watch(open, (value) => {
  if (value) positionPopup()
})
watch(
  () => props.modelValue,
  () => {
    if (open.value) highlight.value = selectedIndex.value
  },
)
onBeforeUnmount(close)
</script>

<template>
  <div class="app-select" :class="{ 'is-open': open, 'is-disabled': disabled }">
    <button
      ref="triggerEl"
      type="button"
      class="app-select-trigger"
      :class="[triggerClass, 'size-' + size]"
      :disabled="disabled"
      role="combobox"
      :aria-expanded="open"
      :aria-controls="popupId"
      @click="toggle"
      @keydown="onKeydown"
    >
      <span class="app-select-label">{{ selectedLabel }}</span>
      <svg class="app-select-caret" viewBox="0 0 20 20" aria-hidden="true">
        <path d="M5 7.5 10 12.5 15 7.5" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" />
      </svg>
    </button>

    <Teleport to="body">
      <div v-if="open" :id="popupId" class="app-select-popup" :style="popupStyle" role="listbox">
        <button
          v-for="(option, index) in options"
          :key="String(option.value)"
          type="button"
          class="app-select-option"
          :class="{ 'is-active': index === selectedIndex, 'is-highlighted': index === highlight }"
          :data-index="index"
          role="option"
          :aria-selected="index === selectedIndex"
          @mouseenter="highlight = index"
          @click="select(option)"
        >
          <span class="option-label">{{ option.label }}</span>
          <svg v-if="index === selectedIndex" class="option-check" viewBox="0 0 20 20" aria-hidden="true">
            <path d="M4.5 10.5 8 14l7.5-8" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
        </button>
        <div v-if="options.length === 0" class="app-select-empty">{{ placeholder }}</div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.app-select {
  position: relative;
  display: block;
  width: 100%;
  min-width: 0;
}
.app-select-trigger {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
  min-width: 0;
  text-align: left;
  background: var(--color-bg, #fff);
  color: var(--color-text, #333);
  border: 1px solid var(--color-border, #d5d9e0);
  border-radius: var(--radius-sm, 6px);
  cursor: pointer;
  font: inherit;
  padding: 8px 10px;
}
.app-select-trigger.size-sm {
  padding: 4px 8px;
  font-size: 13px;
}
.app-select-trigger:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
.app-select-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.app-select-caret {
  width: 14px;
  height: 14px;
  flex-shrink: 0;
  opacity: 0.7;
  transition: transform 0.15s ease;
}
.app-select.is-open .app-select-caret {
  transform: rotate(180deg);
}
.app-select-popup {
  z-index: 1000;
  overflow-y: auto;
  padding: 4px;
  background: var(--color-bg, #fff);
  color: var(--color-text, #333);
  border: 1px solid var(--color-border, #d5d9e0);
  border-radius: var(--radius-sm, 8px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.16);
}
.app-select-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
  padding: 7px 9px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.app-select-option.is-highlighted {
  background: var(--color-bg-sunken, rgba(0, 0, 0, 0.06));
}
.app-select-option.is-active {
  color: var(--color-primary);
  font-weight: 600;
}
.option-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.option-check {
  width: 14px;
  height: 14px;
  flex-shrink: 0;
}
.app-select-empty {
  padding: 8px;
  font-size: 13px;
  color: var(--color-text-muted, #888);
}
</style>
