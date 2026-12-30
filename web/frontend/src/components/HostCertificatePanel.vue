<template>
  <div
    class="mb-3 space-y-2 rounded-md border border-border border-l-3 border-l-emerald-500 bg-muted/40 px-3.5 py-2.5 text-xs break-words"
    aria-live="polite"
  >
    <div class="flex flex-wrap items-center gap-x-3 gap-y-1.5">
      <strong class="font-medium text-foreground">
        {{ row.AutoSSL ? t('word-autosslbadge') : t('word-certmode') }}
      </strong>
      <Badge :variant="badgeVariant">{{ badgeText }}</Badge>
      <div class="flex w-full flex-wrap items-center gap-2 sm:ml-auto sm:w-auto sm:gap-1.5">
        <Button
          v-if="!loadFailed && state && (state.CanRetry || waiting)"
          size="xs"
          variant="default"
          class="h-8 sm:h-7"
          :disabled="requesting || !state.CanRetry"
          @click="onRetry"
        >
          {{ retryLabel }}
        </Button>
        <Button
          size="xs"
          variant="outline"
          class="h-8 sm:h-7"
          :disabled="requesting"
          @click="load"
        >
          {{ t('cert-refresh') }}
        </Button>
      </div>
    </div>

    <div v-if="certs.length" class="space-y-1">
      <div
        v-for="(cert, idx) in certs"
        :key="`${cert.KeyType || cert.Algorithm || idx}-${cert.ExpiresAt}`"
        class="flex flex-wrap items-center gap-x-4 gap-y-1"
      >
        <strong v-if="cert.KeyType || cert.Algorithm" class="font-medium text-foreground">
          {{ formatKeyType(cert.KeyType || cert.Algorithm) }}
        </strong>
        <span>
          <b class="font-medium text-foreground">{{ t('cert-remaining') }}</b>
          <span :class="cert.DaysLeft <= 7 ? 'font-medium text-destructive' : ''">
            {{ ' ' }}{{ cert.DaysLeft }} {{ t('cert-days') }}
          </span>
        </span>
        <span>
          <b class="font-medium text-foreground">{{ t('cert-expiry') }}</b>
          {{ ' ' }}{{ formatDate(cert.ExpiresAt) }}
        </span>
      </div>
    </div>

    <div v-if="hasFacts" class="flex flex-wrap items-center gap-x-4 gap-y-1">
      <span v-if="state.AutoSSLKeyType">
        <b class="font-medium text-foreground">{{ t('cert-keytype') }}</b>
        {{ ' ' }}{{ formatKeyType(state.AutoSSLKeyType) }}
      </span>
      <template v-if="state.FailureLimit">
        <span>
          <b class="font-medium text-foreground">{{ t('cert-failures') }}</b>
          {{ ' ' }}{{ state.Failures }}
        </span>
        <span v-if="state.Failures && !state.Paused">
          <b class="font-medium text-foreground">{{ t('cert-limit') }}</b>
          {{ ' ' }}{{ state.FailureLimit }}
        </span>
        <span v-if="state.LastAttempt">
          <b class="font-medium text-foreground">{{ t('cert-attempt') }}</b>
          {{ ' ' }}{{ formatDate(state.LastAttempt) }}
        </span>
        <span v-if="state.NextRetry">
          <b class="font-medium text-foreground">{{ t('cert-next') }}</b>
          {{ ' ' }}{{ formatDate(state.NextRetry) }}
        </span>
      </template>
      <span v-if="waiting">
        <b class="font-medium text-foreground">{{ t('cert-available') }}</b>
        {{ ' ' }}{{ formatDate(state.RetryAfter) }}
      </span>
    </div>

    <template v-if="state && !loadFailed">
      <p v-if="state.KeyChangePending && state.State === 'valid'">
        {{ t('cert-keypending') }}
      </p>
      <template v-if="state.Paused && !busy && state.State !== 'stopped'">
        <p class="text-destructive">{{ t('cert-pausedhint') }}</p>
        <p v-if="state.DaysLeft > 0">{{ t('cert-stillvalid') }}</p>
      </template>
      <p v-if="state.LastError" class="text-destructive">
        <b class="font-medium">{{ t('cert-error') }}</b>
        <span class="font-mono break-all whitespace-pre-wrap">{{ ' ' }}{{ state.LastError }}</span>
      </p>
    </template>

    <p v-if="loadFailed && errorMessage" class="text-destructive" role="alert">
      {{ langreply(errorMessage) }}
    </p>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { AuthError, fetchHostCertStatus, retryHostCert } from '@/lib/api'
import { langreply, t } from '@/lib/i18n'

const props = defineProps({
  row: { type: Object, required: true },
})

const state = ref(null)
const requesting = ref(false)
const loadFailed = ref(false)
const errorMessage = ref('')
const now = ref(Date.now())

let timer = null
let alive = true
let requestSeq = 0

const STATE_VARIANTS = {
  valid: 'success',
  manual: 'success',
  renewing: 'info',
  issuing: 'info',
  paused: 'destructive',
  invalid: 'destructive',
  expired: 'destructive',
  unavailable: 'destructive',
  backoff: 'warning',
  pending: 'warning',
}

const busy = computed(() => state.value?.State === 'issuing' || state.value?.State === 'renewing')

const cooldownMs = computed(() => {
  if (!state.value?.RetryAfter) return 0
  return state.value.RetryAfter * 1000 - now.value
})

const waiting = computed(
  () =>
    Boolean(state.value) &&
    !state.value.CanRetry &&
    !busy.value &&
    cooldownMs.value > 0 &&
    state.value.State !== 'stopped'
)

const badgeVariant = computed(() => {
  if (loadFailed.value) return 'destructive'
  if (!state.value) return 'secondary'
  return STATE_VARIANTS[state.value.State] || 'secondary'
})

const badgeText = computed(() => {
  if (loadFailed.value) return t('cert-loaderror')
  if (!state.value) return t('cert-loading')
  return t(`cert-${state.value.State}`)
})

const retryLabel = computed(() => {
  if (state.value?.KeyChangePending && state.value?.State === 'valid') return t('cert-reissue')
  if (state.value?.State === 'pending') return t('cert-apply')
  return t('cert-retry')
})

const certs = computed(() => {
  if (!state.value || loadFailed.value) return []
  if (Array.isArray(state.value.Certificates) && state.value.Certificates.length) {
    return state.value.Certificates
  }
  return state.value.ExpiresAt ? [state.value] : []
})

const hasFacts = computed(() => {
  if (!state.value || loadFailed.value) return false
  return Boolean(state.value.AutoSSLKeyType || state.value.FailureLimit || waiting.value)
})

function formatDate(seconds) {
  return new Date(seconds * 1000).toLocaleString()
}

function formatKeyType(value) {
  return String(value || '')
    .replace(/^rsa(\d+)$/, 'RSA $1')
    .replace(/^ecdsa(\d+)$/, 'ECDSA P-$1')
}

function clearPoll() {
  if (timer !== null) {
    clearTimeout(timer)
    timer = null
  }
}

function schedulePoll(data) {
  clearPoll()
  if (!alive || !data) return
  const currentNow = Date.now()
  now.value = currentNow
  const isBusy = data.State === 'issuing' || data.State === 'renewing'
  const cooldown = data.RetryAfter ? data.RetryAfter * 1000 - currentNow : 0
  const isWaiting = !data.CanRetry && !isBusy && cooldown > 0 && data.State !== 'stopped'

  let delay = isBusy ? 2500 : 0
  if (isWaiting) delay = cooldown + 1000
  if (data.NextRetry) {
    const next = Math.max(15000, data.NextRetry * 1000 - currentNow + 1000)
    delay = delay ? Math.min(delay, next) : next
  }
  if (delay) {
    timer = setTimeout(() => {
      if (alive) load()
    }, Math.min(delay, 3600000))
  }
}

async function runAction(action, onSuccess) {
  if (!alive) return
  clearPoll()
  const seq = ++requestSeq
  requesting.value = true
  loadFailed.value = false
  errorMessage.value = ''
  try {
    const res = await action()
    if (!alive || seq !== requestSeq) return
    if (res && res.status === 1) {
      await onSuccess(res)
    } else {
      loadFailed.value = true
      errorMessage.value = res?.msg || ''
    }
  } catch (e) {
    if (e instanceof AuthError) return
    if (!alive || seq !== requestSeq) return
    loadFailed.value = true
    errorMessage.value = ''
  } finally {
    if (alive && seq === requestSeq) {
      requesting.value = false
    }
  }
}

async function load() {
  await runAction(
    () => fetchHostCertStatus(props.row.Id),
    (res) => {
      state.value = res.data || null
      schedulePoll(state.value)
    }
  )
}

async function onRetry() {
  await runAction(
    () => retryHostCert(props.row.Id),
    async () => {
      await load()
    }
  )
}

watch(
  () => [props.row.Id, props.row.IsClose, props.row.AutoSSL, props.row.AutoSSLKeyType, props.row.Scheme],
  () => {
    load()
  }
)

onMounted(load)

onBeforeUnmount(() => {
  alive = false
  requestSeq++
  clearPoll()
})
</script>
