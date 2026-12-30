<template>
  <div class="mx-auto w-full max-w-5xl space-y-3 p-3 md:p-4">
    <div class="flex items-center gap-2.5">
      <RouterLink
        :to="backTo"
        :class="buttonVariants({ variant: 'outline', size: 'icon-sm' })"
        class="size-9 shrink-0 sm:size-8"
      >
        <ArrowLeft class="size-3.5" />
      </RouterLink>
      <h1 class="text-base font-semibold tracking-tight md:text-lg">
        {{ isEdit ? t('page-hostedit') : t('page-hostadd') }}
      </h1>
    </div>

    <form class="form-compact space-y-3" @submit.prevent="submit">
      <FormCard :icon="IdCard" :title="t('word-formbasic')">
        <div class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2">
          <FormField :label="t('word-clientid')" for-id="client_id" required>
            <Select v-model="form.client_id">
              <SelectTrigger id="client_id">
                <SelectValue :placeholder="t('word-select')" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="client in clients" :key="client.Id" :value="String(client.Id)">
                  {{ client.Id }}-{{ client.Remark }}
                </SelectItem>
              </SelectContent>
            </Select>
          </FormField>

          <FormField :label="t('word-remark')" for-id="remark">
            <Input id="remark" v-model="form.remark" name="remark" :placeholder="t('word-remark')" />
          </FormField>

          <FormField :label="t('word-host')" for-id="host" required>
            <Input id="host" v-model="form.host" name="host" :placeholder="t('info-suchashost')" />
          </FormField>

          <FormField :label="t('word-scheme')" for-id="scheme">
            <Select v-model="form.scheme">
              <SelectTrigger id="scheme"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="all">{{ t('word-all') }}</SelectItem>
                <SelectItem value="http">{{ t('word-http') }}</SelectItem>
                <SelectItem value="https">{{ t('word-https') }}</SelectItem>
              </SelectContent>
            </Select>
          </FormField>
        </div>
      </FormCard>

      <FormCard v-show="showHttps" :icon="Lock" :title="t('word-formhttps')">
        <div class="space-y-3">
          <div class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2">
            <FormField v-show="form.scheme === 'all'" :label="t('word-httpsredirect')" for-id="AutoHttps">
              <Select v-model="form.AutoHttps">
                <SelectTrigger id="AutoHttps"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="0">{{ t('word-no') }}</SelectItem>
                  <SelectItem value="1">{{ t('word-yes') }}</SelectItem>
                </SelectContent>
              </Select>
            </FormField>

            <FormField :label="t('word-certmode')" for-id="auto_ssl">
              <Select v-model="form.auto_ssl">
                <SelectTrigger id="auto_ssl"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="0">{{ t('word-manualssl') }}</SelectItem>
                  <SelectItem value="1">{{ t('word-autossl') }}</SelectItem>
                </SelectContent>
              </Select>
            </FormField>

            <FormField
              v-show="isAutoSSL"
              :label="t('word-certkeytype')"
              for-id="auto_ssl_key_type"
              :hint="t('info-certkeytype')"
            >
              <Select v-model="form.auto_ssl_key_type">
                <SelectTrigger id="auto_ssl_key_type"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="rsa2048">RSA 2048</SelectItem>
                  <SelectItem value="rsa3072">RSA 3072</SelectItem>
                  <SelectItem value="rsa4096">RSA 4096</SelectItem>
                  <SelectItem value="ecdsa256">ECDSA P-256</SelectItem>
                  <SelectItem value="ecdsa384">ECDSA P-384</SelectItem>
                </SelectContent>
              </Select>
            </FormField>

            <FormField
              v-if="!isAutoSSL && certPairs.length"
              :label="t('word-certfromglobal')"
              for-id="cert_pair"
              :hint="t('info-certfromglobal')"
            >
              <Select :model-value="selectedCertIndex" @update:model-value="applyCertPair">
                <SelectTrigger id="cert_pair">
                  <SelectValue :placeholder="t('info-certfromglobalplaceholder')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="(pair, idx) in certPairs" :key="idx" :value="String(idx)">
                    {{ pair.remark || `${t('word-certlist')} ${idx + 1}` }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </FormField>
          </div>

          <div
            v-show="isAutoSSL"
            class="rounded-md border border-border bg-muted/40 px-3 py-2 text-xs leading-relaxed text-muted-foreground"
          >
            <span>{{ t('info-autossl') }}</span>
            {{ ' ' }}
            <a
              href="https://letsencrypt.org/repository/"
              target="_blank"
              rel="noopener noreferrer"
              class="text-foreground underline"
            >{{ t('info-autosslterms') }}</a>
            <p v-if="isEdit && hadManualCert" class="mt-1.5 font-medium text-destructive">
              {{ t('info-autosslreplace') }}
            </p>
          </div>

          <FormField v-show="!isAutoSSL" :label="t('word-httpscert')" for-id="cert_file_path">
            <Textarea
              id="cert_file_path"
              v-model="form.cert_file_path"
              name="cert_file_path"
              rows="3"
              class="font-mono break-all"
              :placeholder="t('info-cert-placeholder')"
              @dragover.prevent
              @drop.prevent="onDropFile($event, 'cert_file_path')"
            />
          </FormField>

          <FormField v-show="!isAutoSSL" :label="t('word-httpskey')" for-id="key_file_path">
            <Textarea
              id="key_file_path"
              v-model="form.key_file_path"
              name="key_file_path"
              rows="3"
              class="font-mono break-all"
              :placeholder="t('info-key-placeholder')"
              @dragover.prevent
              @drop.prevent="onDropFile($event, 'key_file_path')"
            />
          </FormField>
        </div>
      </FormCard>

      <FormCard :icon="ArrowLeftRight" :title="t('word-formforward')">
        <div class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2">
          <FormField :label="t('word-urlroute')" for-id="location">
            <Input id="location" v-model="form.location" name="location" :placeholder="t('info-unrestricted')" />
          </FormField>

          <FormField v-if="boot.allowLocalProxy" :label="t('word-proxytolocal')" for-id="local_proxy">
            <Select v-model="form.local_proxy">
              <SelectTrigger id="local_proxy"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="0">{{ t('word-no') }}</SelectItem>
                <SelectItem value="1">{{ t('word-yes') }}</SelectItem>
              </SelectContent>
            </Select>
          </FormField>

          <FormField
            :label="t('word-target')"
            for-id="target"
            required
            :hint="t('info-targethost')"
            class="sm:col-span-2"
          >
            <Textarea id="target" v-model="form.target" name="target" rows="3" :placeholder="t('info-suchasiplist')" />
          </FormField>

          <FormField
            label="PROXY Protocol"
            for-id="proto_version"
            :hint="t('info-proxyprotocol-host-tip')"
          >
            <Select v-model="form.proto_version">
              <SelectTrigger id="proto_version"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="none">{{ t('info-proxyprotocol-off') }}</SelectItem>
                <SelectItem value="V1">V1</SelectItem>
                <SelectItem value="V2">V2</SelectItem>
              </SelectContent>
            </Select>
          </FormField>

          <FormField :label="t('word-requesthost')" for-id="hostchange">
            <Input id="hostchange" v-model="form.hostchange" name="hostchange" :placeholder="t('word-requesthost')" />
          </FormField>

          <FormField
            :label="t('word-requestheader')"
            for-id="header"
            :hint="t('info-header')"
            class="sm:col-span-2"
          >
            <Textarea id="header" v-model="form.header" name="header" rows="2" placeholder="Cache-Control: no-cache" />
          </FormField>
        </div>
      </FormCard>

      <FormActions
        :cancel-to="backTo"
        :submit-text="isEdit ? t('word-save') : t('word-add')"
        :loading="saving || loading"
        :icon="Save"
      />
    </form>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { ArrowLeft, ArrowLeftRight, IdCard, Lock, Save } from 'lucide-vue-next'
import { buttonVariants } from '@/components/ui/button'
import { Input, Textarea } from '@/components/ui/form'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import FormCard from '@/components/FormCard.vue'
import FormField from '@/components/FormField.vue'
import FormActions from '@/components/FormActions.vue'
import { boot } from '@/lib/bootstrap'
import { fetchClients, fetchGlobal, fetchHost, post } from '@/lib/api'
import { langreply, t } from '@/lib/i18n'

const route = useRoute()
const router = useRouter()
const isEdit = computed(() => route.name === 'host-edit')
const hostId = computed(() => route.params.id)

const showHttps = computed(() => form.scheme === 'all' || form.scheme === 'https')
const isAutoSSL = computed(() => showHttps.value && form.auto_ssl === '1')
const hadManualCert = ref(false)
const backTo = computed(() =>
  route.query.client_id
    ? { path: '/hosts', query: { client_id: String(route.query.client_id) } }
    : '/hosts'
)

const form = reactive({
  id: '',
  client_id: '',
  remark: '',
  host: '',
  scheme: 'all',
  AutoHttps: '0',
  auto_ssl: '0',
  auto_ssl_key_type: 'rsa2048',
  cert_file_path: '',
  key_file_path: '',
  location: '',
  local_proxy: '0',
  target: '',
  proto_version: 'none',
  header: '',
  hostchange: '',
})

const clients = ref([])
const loading = ref(false)
const saving = ref(false)

// 全局参数里维护的证书对，下拉选择后自动填入证书/私钥（仍可手动修改）。
const certPairs = ref([])
const selectedCertIndex = computed(() => {
  const idx = certPairs.value.findIndex(
    (pair) => pair.cert === form.cert_file_path && pair.key === form.key_file_path
  )
  return idx >= 0 ? String(idx) : ''
})

function applyCertPair(value) {
  const pair = certPairs.value[Number(value)]
  if (!pair) return
  form.cert_file_path = pair.cert || ''
  form.key_file_path = pair.key || ''
}

async function loadCertPairs() {
  try {
    const data = await fetchGlobal()
    certPairs.value = Array.isArray(data.certList)
      ? data.certList.map((pair) => ({
          remark: pair.Remark || '',
          cert: pair.Cert || '',
          key: pair.Key || '',
        }))
      : []
  } catch (e) {
    // 证书列表加载失败不影响手动填写证书
    toast.error(langreply(e.message || 'load failed'))
  }
}

async function loadClients() {
  try {
    const res = await fetchClients({ order: 'asc', offset: 0, limit: 999 })
    clients.value = Array.isArray(res.rows) ? res.rows : []
    if (!isEdit.value) {
      const queryClient = route.query.client_id ? String(route.query.client_id) : ''
      if (queryClient && clients.value.some((c) => String(c.Id) === queryClient)) {
        form.client_id = queryClient
      } else if (!form.client_id && clients.value.length) {
        form.client_id = String(clients.value[0].Id)
      }
    }
  } catch (e) {
    toast.error(langreply(e.message || 'load failed'))
  }
}

async function loadHost() {
  loading.value = true
  try {
    const res = await fetchHost(hostId.value)
    if (!res || res.code !== 1 || !res.data) {
      toast.error(t('word-norecords'))
      return
    }
    const h = res.data
    form.id = h.Id
    form.client_id = String(h.Client?.Id || '')
    form.remark = h.Remark || ''
    form.host = h.Host || ''
    form.scheme = h.Scheme || 'all'
    form.AutoHttps = h.AutoHttps ? '1' : '0'
    form.auto_ssl = h.AutoSSL ? '1' : '0'
    form.auto_ssl_key_type = h.AutoSSLKeyType || 'rsa2048'
    hadManualCert.value = Boolean(h.CertFilePath || h.KeyFilePath)
    form.cert_file_path = h.CertFilePath || ''
    form.key_file_path = h.KeyFilePath || ''
    form.location = h.Location || ''
    form.local_proxy = h.Target?.LocalProxy ? '1' : '0'
    form.target = h.Target?.TargetStr || ''
    form.proto_version = h.ProtoVersion || 'none'
    form.header = h.HeaderChange || ''
    form.hostchange = h.HostChange || ''
  } catch (e) {
    toast.error(langreply(e.message || 'load failed'))
  } finally {
    loading.value = false
  }
}

function onDropFile(event, field) {
  const file = event.dataTransfer?.files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = (e) => {
    form[field] = String(e.target?.result || '')
  }
  reader.readAsText(file)
}

function validate() {
  if (!form.client_id) return false
  if (!form.host.trim()) return false
  if (!form.target.trim()) return false
  return true
}

async function submit() {
  if (saving.value) return
  if (!validate()) {
    toast.warning(t('info-requiredfields'))
    return
  }
  saving.value = true
  try {
    const payload = {
      client_id: form.client_id,
      remark: form.remark,
      host: form.host,
      scheme: form.scheme,
      AutoHttps: form.scheme === 'all' ? form.AutoHttps : '0',
      auto_ssl: showHttps.value ? form.auto_ssl : '0',
      location: form.location,
      target: form.target,
      proto_version: form.proto_version === 'none' ? '' : form.proto_version,
      header: form.header,
      hostchange: form.hostchange,
    }
    if (isAutoSSL.value) {
      payload.auto_ssl_key_type = form.auto_ssl_key_type
    } else if (showHttps.value) {
      payload.cert_file_path = form.cert_file_path
      payload.key_file_path = form.key_file_path
    }
    if (boot.allowLocalProxy) payload.local_proxy = form.local_proxy
    if (isEdit.value) payload.id = hostId.value
    const res = await post(isEdit.value ? '/index/edithost' : '/index/addhost', payload)
    if (res.status === 1) {
      toast.success(langreply(res.msg))
      router.push(backTo.value)
    } else {
      toast.error(langreply(res.msg))
    }
  } catch (e) {
    toast.error(langreply(e.message || 'save failed'))
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  loadCertPairs()
  if (isEdit.value) {
    await loadHost()
    await loadClients()
  } else {
    if (route.query.client_id) form.client_id = String(route.query.client_id)
    await loadClients()
  }
})
</script>
