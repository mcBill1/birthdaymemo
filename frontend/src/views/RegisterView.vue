<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import * as api from '@/api'
import type { InviteInfo } from '@/api/types'
import { ApiError } from '@/api/client'
import { useI18nStore } from '@/stores/i18n'
import ToastContainer from '@/components/ToastContainer.vue'
import LanguageSwitcher from '@/components/LanguageSwitcher.vue'

const route = useRoute()
const router = useRouter()
const i18n = useI18nStore()
const t = i18n.t

const token = computed(() => {
  const raw = route.query.token
  return typeof raw === 'string' ? raw.trim() : ''
})

const loading = ref(true)
const info = ref<InviteInfo | null>(null)
const form = ref({ username: '', password: '', confirm: '' })
const error = ref('')
const submitting = ref(false)

// 链接不可用的原因 → i18n key
const reasonKey = computed(() => {
  switch (info.value?.status) {
    case 'expired':
      return 'register.expired'
    case 'exhausted':
      return 'register.exhausted'
    case 'revoked':
      return 'register.revoked'
    default:
      return 'register.invalid'
  }
})

const usable = computed(() => info.value?.status === 'active')

async function checkLink() {
  loading.value = true
  if (!token.value) {
    info.value = { status: 'invalid', remaining: 0, max_uses: 0, expires_at: '' }
    loading.value = false
    return
  }
  try {
    info.value = await api.getInviteInfo(token.value)
  } catch {
    info.value = { status: 'invalid', remaining: 0, max_uses: 0, expires_at: '' }
  } finally {
    loading.value = false
  }
}

onMounted(checkLink)

function formatTime(s: string): string {
  if (!s) return ''
  try {
    return new Date(s).toLocaleString()
  } catch {
    return s
  }
}

async function onSubmit() {
  error.value = ''
  if (!form.value.username || !form.value.password) {
    error.value = t('common.required')
    return
  }
  if (form.value.password !== form.value.confirm) {
    error.value = t('register.passwordMismatch')
    return
  }
  submitting.value = true
  try {
    await api.registerViaInvite(token.value, form.value.username, form.value.password)
    router.replace({ name: 'login', query: { registered: '1' } })
  } catch (e) {
    const err = e as ApiError
    error.value = err.message || t('common.failed')
    // 名额被抢占 / 链接失效后，重新拉一次状态，避免用户对着无效链接继续填
    if (err.code === 1 || err.code === 3) checkLink()
  } finally {
    submitting.value = false
  }
}

function backToLogin() {
  router.replace({ name: 'login' })
}
</script>

<template>
  <div class="login-page">
    <ToastContainer />
    <LanguageSwitcher />
    <form v-if="usable" class="login-card card" @submit.prevent="onSubmit">
      <img class="login-logo" src="/logo512.png" :alt="t('app.name')" />
      <h1 class="login-title">{{ t('app.name') }}</h1>
      <h2 class="login-subtitle">{{ t('register.title') }}</h2>

      <p class="hint">{{ t('register.subtitle') }}</p>
      <p class="meta">
        {{ t('register.remaining') }}: {{ info?.remaining }}
        <span v-if="info?.max_uses"> / {{ info.max_uses }}</span>
        <span v-if="info?.expires_at"> · {{ t('register.validUntil') }} {{ formatTime(info.expires_at) }}</span>
      </p>

      <div v-if="error" class="error-box">{{ error }}</div>

      <div class="col">
        <label>{{ t('register.username') }}</label>
        <input v-model="form.username" type="text" autocomplete="username" :placeholder="t('register.username')" />
      </div>
      <div class="col mt-16">
        <label>{{ t('register.password') }}</label>
        <input
          v-model="form.password"
          type="password"
          autocomplete="new-password"
          :placeholder="t('register.password')"
        />
      </div>
      <div class="col mt-16">
        <label>{{ t('register.confirmPassword') }}</label>
        <input
          v-model="form.confirm"
          type="password"
          autocomplete="new-password"
          :placeholder="t('register.confirmPassword')"
        />
      </div>

      <button type="submit" class="primary submit-btn mt-24" :disabled="submitting">
        {{ submitting ? t('common.loading') : t('register.submit') }}
      </button>
      <button type="button" class="link-btn mt-16" @click="backToLogin">{{ t('register.backToLogin') }}</button>
    </form>

    <div v-else class="login-card card">
      <img class="login-logo" src="/logo512.png" :alt="t('app.name')" />
      <h1 class="login-title">{{ t('app.name') }}</h1>
      <div v-if="loading" class="loading">{{ t('register.loading') }}</div>
      <template v-else>
        <div class="error-box">{{ t(reasonKey) }}</div>
        <p class="hint">{{ t('register.contactAdmin') }}</p>
        <button type="button" class="primary submit-btn mt-24" @click="backToLogin">
          {{ t('register.backToLogin') }}
        </button>
      </template>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-hover));
}
.login-card {
  width: 100%;
  max-width: 380px;
  padding: 32px 28px;
  box-shadow: var(--shadow-md);
}
.login-logo {
  width: 72px;
  height: 72px;
  display: block;
  margin: 0 auto 12px;
  border-radius: 16px;
  object-fit: contain;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}
.login-title {
  font-size: 22px;
  font-weight: 700;
  text-align: center;
  color: var(--color-primary);
}
.login-subtitle {
  font-size: 14px;
  font-weight: 400;
  text-align: center;
  color: var(--color-text-muted);
  margin-top: 4px;
  margin-bottom: 12px;
}
.hint {
  font-size: 13px;
  color: var(--color-text-muted);
  text-align: center;
  margin-bottom: 8px;
}
.meta {
  font-size: 12px;
  color: var(--color-text-muted);
  text-align: center;
  margin-bottom: 16px;
}
.loading {
  text-align: center;
  padding: 16px 0;
  color: var(--color-text-muted);
}
.error-box {
  background: rgba(231, 76, 60, 0.1);
  color: var(--color-danger);
  border: 1px solid var(--color-danger);
  border-radius: var(--radius-sm);
  padding: 8px 12px;
  font-size: 13px;
  margin-bottom: 16px;
  text-align: center;
}
.submit-btn {
  width: 100%;
  padding: 10px;
  font-size: 15px;
}
.link-btn {
  width: 100%;
  background: transparent;
  border: none;
  color: var(--color-text-muted);
  font-size: 13px;
  cursor: pointer;
}
</style>
