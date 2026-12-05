<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import * as api from '@/api'
import type { User, InviteLink, InviteDurationUnit } from '@/api/types'
import { ApiError } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import { useI18nStore } from '@/stores/i18n'
import { useToast } from '@/composables/useToast'
import { showConfirm } from '@/composables/useConfirm'
import AppSelect from '@/components/AppSelect.vue'

const auth = useAuthStore()
const i18n = useI18nStore()
const t = i18n.t
const toast = useToast()

const users = ref<User[]>([])
const loading = ref(false)

const showCreate = ref(false)
const showReset = ref(false)
const resetTarget = ref<User | null>(null)
const createForm = ref({ username: '', password: '' })
const resetForm = ref({ password: '' })
const saving = ref(false)

// ---- 邀请链接 ----
const inviteLinks = ref<InviteLink[]>([])
const inviteLoading = ref(false)
const showInvite = ref(false)
const inviteSaving = ref(false)
// 预设：1 小时 / 24 小时 / 自定义
const inviteForm = ref({
  preset: '24h' as '1h' | '24h' | 'custom',
  value: 7,
  unit: 'day' as InviteDurationUnit,
  maxUses: 1,
})

async function load() {
  loading.value = true
  try {
    users.value = await api.listUsers()
  } catch (e) {
    toast.error((e as ApiError).message)
  } finally {
    loading.value = false
  }
}

async function loadInvites() {
  inviteLoading.value = true
  try {
    inviteLinks.value = await api.listInviteLinks()
  } catch (e) {
    toast.error((e as ApiError).message)
  } finally {
    inviteLoading.value = false
  }
}

onMounted(() => {
  load()
  loadInvites()
})

function openCreate() {
  createForm.value = { username: '', password: '' }
  showCreate.value = true
}
function openReset(u: User) {
  resetTarget.value = u
  resetForm.value = { password: '' }
  showReset.value = true
}

async function doCreate() {
  if (!createForm.value.username || !createForm.value.password) {
    toast.error(t('common.required'))
    return
  }
  saving.value = true
  try {
    await api.createUser(createForm.value.username, createForm.value.password)
    toast.success(t('common.success'))
    showCreate.value = false
    load()
  } catch (e) {
    toast.error((e as ApiError).message)
  } finally {
    saving.value = false
  }
}

async function doReset() {
  if (!resetTarget.value || !resetForm.value.password) {
    toast.error(t('common.required'))
    return
  }
  saving.value = true
  try {
    await api.resetUserPassword(resetTarget.value.id, resetForm.value.password)
    toast.success(t('common.success'))
    showReset.value = false
  } catch (e) {
    toast.error((e as ApiError).message)
  } finally {
    saving.value = false
  }
}

async function remove(u: User, e: MouseEvent) {
  if (u.id === auth.user?.id) {
    toast.error(t('admin.cannotDeleteSelf'))
    return
  }
  // 任务3：使用自定义 ConfirmDialog 替代浏览器 confirm()
  // 弹窗定位到点击的删除按钮右下方
  const target = e.currentTarget as HTMLElement
  const rect = target.getBoundingClientRect()
  const ok = await showConfirm(t('admin.deleteConfirm') + ' "' + u.username + '"?', {
    x: rect.left,
    y: rect.bottom + 4,
  })
  if (!ok) return
  try {
    await api.deleteUser(u.id)
    toast.success(t('common.success'))
    load()
  } catch (e) {
    toast.error((e as ApiError).message)
  }
}

// ---- 邀请链接操作 ----

// 自定义下拉框选项
const presetOptions = computed(() => [
  { value: '1h', label: `1 ${t('admin.unitHour')}` },
  { value: '24h', label: `24 ${t('admin.unitHour')}` },
  { value: 'custom', label: t('admin.custom') },
])
const unitOptions = computed(() => [
  { value: 'minute', label: t('admin.unitMinute') },
  { value: 'hour', label: t('admin.unitHour') },
  { value: 'day', label: t('admin.unitDay') },
])
function setPreset(v: string | number) {
  inviteForm.value.preset = String(v) as '1h' | '24h' | 'custom'
}
function setUnit(v: string | number) {
  inviteForm.value.unit = String(v) as InviteDurationUnit
}

function openInvite() {
  inviteForm.value = { preset: '24h', value: 7, unit: 'day', maxUses: 1 }
  showInvite.value = true
}

async function doCreateInvite() {
  const f = inviteForm.value
  let value = 1
  let unit: InviteDurationUnit = 'hour'
  if (f.preset === '1h') {
    value = 1
    unit = 'hour'
  } else if (f.preset === '24h') {
    value = 24
    unit = 'hour'
  } else {
    value = f.value
    unit = f.unit
    if (!value || value < 1) {
      toast.error(t('admin.inviteDurationInvalid'))
      return
    }
  }
  if (!f.maxUses || f.maxUses < 1) {
    toast.error(t('admin.inviteMaxUsesInvalid'))
    return
  }
  inviteSaving.value = true
  try {
    await api.createInviteLink(value, unit, f.maxUses)
    toast.success(t('admin.inviteCreated'))
    showInvite.value = false
    loadInvites()
  } catch (e) {
    toast.error((e as ApiError).message)
  } finally {
    inviteSaving.value = false
  }
}

// 链接按 hash 路由拼接，直接指向 /register?token=...
function shareLink(l: InviteLink): string {
  return `${window.location.origin}${window.location.pathname}#/register?token=${l.token}`
}

async function copyLink(l: InviteLink) {
  const text = shareLink(l)
  try {
    await navigator.clipboard.writeText(text)
  } catch {
    // 非安全上下文（http）下 clipboard 不可用，退回到临时 textarea
    const ta = document.createElement('textarea')
    ta.value = text
    ta.style.position = 'fixed'
    ta.style.opacity = '0'
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    document.body.removeChild(ta)
  }
  toast.success(t('admin.inviteCopied'))
}

async function revokeInvite(l: InviteLink, e: MouseEvent) {
  const target = e.currentTarget as HTMLElement
  const rect = target.getBoundingClientRect()
  const ok = await showConfirm(t('admin.inviteRevokeConfirm'), { x: rect.left, y: rect.bottom + 4 })
  if (!ok) return
  try {
    await api.revokeInviteLink(l.id)
    toast.success(t('common.success'))
    loadInvites()
  } catch (e) {
    toast.error((e as ApiError).message)
  }
}

function statusClass(status: string): string {
  return 'status-' + status
}

function statusLabel(status: string): string {
  switch (status) {
    case 'active':
      return t('admin.statusActive')
    case 'expired':
      return t('admin.statusExpired')
    case 'exhausted':
      return t('admin.statusExhausted')
    case 'revoked':
      return t('admin.statusRevoked')
    default:
      return status
  }
}

function shortToken(token: string): string {
  return token.length > 12 ? `${token.slice(0, 6)}…${token.slice(-4)}` : token
}

const canSubmitInvite = computed(() => {
  const f = inviteForm.value
  return f.maxUses >= 1 && (f.preset !== 'custom' || f.value >= 1)
})

function formatTime(s: string): string {
  try {
    return new Date(s).toLocaleString()
  } catch {
    return s
  }
}
</script>

<template>
  <div class="users-view">
    <div class="row between mb-16">
      <h2 class="page-title">{{ t('admin.users') }}</h2>
      <button class="primary" @click="openCreate">+ {{ t('admin.newUser') }}</button>
    </div>

    <div v-if="loading" class="loading">{{ t('common.loading') }}</div>

    <div v-else class="card table-wrap">
      <table>
        <thead>
          <tr>
            <th>{{ t('admin.username') }}</th>
            <th>{{ t('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in users" :key="u.id">
            <td>
              <div class="user-cell">
                <span class="uname">{{ u.username }}</span>
                <span class="badge" :class="u.role">{{ t('role.' + u.role) }}</span>
                <span class="muted created">{{ formatTime(u.created_at) }}</span>
              </div>
            </td>
            <td>
              <div class="row gap-8">
                <button @click="openReset(u)">{{ t('admin.resetPassword') }}</button>
                <button class="danger" :disabled="u.id === auth.user?.id" @click="remove(u, $event)">
                  {{ t('common.delete') }}
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 邀请链接 -->
    <div class="row between mt-32 mb-16">
      <h2 class="page-title">{{ t('admin.inviteLinks') }}</h2>
      <button class="primary" @click="openInvite">+ {{ t('admin.newInviteLink') }}</button>
    </div>
    <p class="hint-text">{{ t('admin.inviteLinkHint') }}</p>

    <div v-if="inviteLoading" class="loading">{{ t('common.loading') }}</div>
    <div v-else-if="inviteLinks.length === 0" class="card empty-card">{{ t('admin.inviteEmpty') }}</div>
    <div v-else class="card table-wrap">
      <table>
        <thead>
          <tr>
            <th>{{ t('admin.inviteLink') }}</th>
            <th>{{ t('admin.inviteStatus') }}</th>
            <th>{{ t('admin.inviteRemaining') }}</th>
            <th>{{ t('admin.inviteExpiresAt') }}</th>
            <th>{{ t('admin.inviteUsers') }}</th>
            <th>{{ t('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="l in inviteLinks" :key="l.id">
            <td>
              <div class="link-cell">
                <code class="token">{{ shortToken(l.token) }}</code>
                <button class="small" @click="copyLink(l)">{{ t('admin.inviteCopy') }}</button>
              </div>
            </td>
            <td>
              <span class="status-pill" :class="statusClass(l.status)">{{ statusLabel(l.status) }}</span>
            </td>
            <td>{{ l.remaining }} / {{ l.max_uses }}</td>
            <td class="nowrap">{{ formatTime(l.expires_at) }}</td>
            <td>
              <div v-if="l.users.length === 0" class="muted">{{ t('admin.inviteNoUsers') }}</div>
              <div v-else class="user-chips">
                <span v-for="u in l.users" :key="u.username" class="chip">{{ u.username }}</span>
              </div>
            </td>
            <td>
              <button class="danger" :disabled="l.status === 'revoked'" @click="revokeInvite(l, $event)">
                {{ t('admin.inviteRevoke') }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Create user modal -->
    <div v-if="showCreate" class="modal-backdrop" @click.self="showCreate = false">
      <div class="modal" role="dialog" aria-modal="true">
        <h3 class="modal-title">{{ t('admin.newUser') }}</h3>
        <div class="col mt-16">
          <label>{{ t('admin.username') }}</label>
          <input v-model="createForm.username" type="text" />
        </div>
        <div class="col mt-16">
          <label>{{ t('admin.initialPassword') }}</label>
          <input v-model="createForm.password" type="password" autocomplete="new-password" />
        </div>
        <div class="row between mt-24 actions">
          <button @click="showCreate = false">{{ t('common.cancel') }}</button>
          <button class="primary" :disabled="saving" @click="doCreate">{{ t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- Reset password modal -->
    <div v-if="showReset" class="modal-backdrop" @click.self="showReset = false">
      <div class="modal" role="dialog" aria-modal="true">
        <h3 class="modal-title">{{ t('admin.resetPassword') }} - {{ resetTarget?.username }}</h3>
        <div class="col mt-16">
          <label>{{ t('login.newPassword') }}</label>
          <input v-model="resetForm.password" type="password" autocomplete="new-password" />
        </div>
        <div class="row between mt-24 actions">
          <button @click="showReset = false">{{ t('common.cancel') }}</button>
          <button class="primary" :disabled="saving" @click="doReset">{{ t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- Create invite link modal -->
    <div v-if="showInvite" class="modal-backdrop" @click.self="showInvite = false">
      <div class="modal" role="dialog" aria-modal="true">
        <h3 class="modal-title">{{ t('admin.newInviteLink') }}</h3>

        <div class="col mt-16">
          <label>{{ t('admin.inviteDuration') }}</label>
          <AppSelect :model-value="inviteForm.preset" :options="presetOptions" @update:model-value="setPreset" />
        </div>

        <div v-if="inviteForm.preset === 'custom'" class="row gap-8 mt-16">
          <input v-model.number="inviteForm.value" type="number" min="1" class="num-input" />
          <AppSelect :model-value="inviteForm.unit" :options="unitOptions" @update:model-value="setUnit" />
        </div>

        <div class="col mt-16">
          <label>{{ t('admin.inviteMaxUses') }}</label>
          <input v-model.number="inviteForm.maxUses" type="number" min="1" max="1000" />
        </div>

        <div class="row between mt-24 actions">
          <button @click="showInvite = false">{{ t('common.cancel') }}</button>
          <button class="primary" :disabled="inviteSaving || !canSubmitInvite" @click="doCreateInvite">
            {{ t('common.save') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.users-view {
  display: flex;
  flex-direction: column;
}
.page-title {
  font-size: 20px;
  font-weight: 700;
}
.loading {
  text-align: center;
  padding: 32px;
  color: var(--color-text-muted);
}
.table-wrap {
  padding: 0;
  overflow-x: auto;
}
.user-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.uname {
  font-weight: 600;
}
.badge {
  display: inline-block;
  padding: 1px 8px;
  border-radius: 10px;
  font-size: 12px;
  align-self: flex-start;
}
.badge.admin {
  background: var(--color-primary);
  color: #fff;
}
.badge.user {
  background: var(--color-bg-sunken);
  color: var(--color-text-muted);
}
.created {
  font-size: 12px;
}
.muted {
  color: var(--color-text-muted);
}
.modal-title {
  font-size: 16px;
  font-weight: 600;
}
.actions {
  justify-content: flex-end;
}
.mt-32 {
  margin-top: 32px;
}
.hint-text {
  font-size: 12px;
  color: var(--color-text-muted);
  margin-bottom: 12px;
}
.empty-card {
  padding: 24px;
  text-align: center;
  color: var(--color-text-muted);
  font-size: 13px;
}
.link-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}
.token {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
  background: var(--color-bg-sunken);
  padding: 2px 6px;
  border-radius: var(--radius-sm);
}
button.small {
  padding: 2px 8px;
  font-size: 12px;
}
.status-pill {
  display: inline-block;
  padding: 1px 8px;
  border-radius: 10px;
  font-size: 12px;
  white-space: nowrap;
}
.status-active {
  background: rgba(46, 204, 113, 0.15);
  color: #27ae60;
}
.status-expired,
.status-exhausted {
  background: rgba(241, 196, 15, 0.18);
  color: #b7950b;
}
.status-revoked {
  background: rgba(231, 76, 60, 0.12);
  color: var(--color-danger);
}
.user-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
.chip {
  font-size: 12px;
  background: var(--color-bg-sunken);
  padding: 1px 8px;
  border-radius: 10px;
}
.nowrap {
  white-space: nowrap;
  font-size: 12px;
}
.num-input {
  width: 100px;
}
.unit-select {
  flex: 1;
}
</style>
