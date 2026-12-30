<template>
  <div class="page-container">
    <Card class="gap-0 py-0">
      <CardHeader class="border-b px-4 py-3.5 sm:px-5 sm:py-4">
        <CardTitle>{{ t('page-hostlist') }}</CardTitle>
      </CardHeader>
      <CardContent class="p-3 sm:p-5">
        <DataTable
          v-model:selected="selectedIds"
          v-model:expanded="expandedIds"
          v-model:search="search"
          :rows="rows"
          :total="total"
          :loading="loading"
          :columns="columns"
          :page="page"
          :page-size="pageSize"
          :page-sizes="pageSizes"
          :sort-by="sortBy"
          :sort-order="sortOrder"
          selectable
          expandable
          row-key="Id"
          @update:page="onPageChange"
          @update:page-size="onPageSizeChange"
          @update:search="onSearch"
          @sort="onSort"
          @refresh="load"
        >
          <template #toolbar>
            <RouterLink
              :to="addLink"
              :class="buttonVariants({ variant: 'default', size: 'sm' })"
              class="h-10 md:h-9"
            >
              <Plus class="size-3.5" />
              {{ t('word-add') }}
            </RouterLink>
            <Button variant="destructive" size="sm" class="h-10 md:h-9" :disabled="loading" @click="askBatchDelete">
              <Trash2 class="size-3.5" />
              {{ t('word-batchdelete') }}
            </Button>
          </template>

          <template #mobile-card="{ row, expanded, selected, toggleExpand, toggleSelect }">
            <div class="space-y-3">
              <div class="flex items-start gap-2.5">
                <Checkbox
                  class="mt-0.5"
                  :model-value="selected"
                  aria-label="Select row"
                  @update:model-value="toggleSelect"
                />
                <div class="min-w-0 flex-1 space-y-1.5">
                  <div class="flex items-start gap-1.5">
                    <span class="mt-0.5 shrink-0 font-mono text-xs text-muted-foreground">#{{ row.Id }}</span>
                    <a
                      :href="hostUrl(row)"
                      target="_blank"
                      rel="noopener noreferrer"
                      class="min-w-0 flex-1 text-sm font-semibold break-words [overflow-wrap:anywhere] text-blue-600 hover:underline"
                    >{{ hostText(row) }}</a>
                  </div>
                  <div class="flex flex-wrap items-center gap-1.5">
                    <Badge variant="secondary">{{ schemeLabel(row.Scheme) }}</Badge>
                    <Badge v-if="row.AutoSSL" variant="info">{{ t('word-autosslbadge') }}</Badge>
                    <Badge :variant="!row.IsClose ? 'success' : 'muted'">
                      {{ !row.IsClose ? t('word-open') : t('word-close') }}
                    </Badge>
                    <Badge :variant="row.Client?.IsConnect ? 'success' : 'muted'">
                      {{ row.Client?.IsConnect ? t('word-online') : t('word-offline') }}
                    </Badge>
                  </div>
                </div>
              </div>

              <div class="grid grid-cols-2 gap-x-3 gap-y-2 text-xs">
                <div class="min-w-0">
                  <div class="text-[11px] text-muted-foreground">{{ t('word-target') }}</div>
                  <div class="break-all text-foreground">{{ row.Target?.TargetStr || '-' }}</div>
                </div>
                <div class="min-w-0">
                  <div class="text-[11px] text-muted-foreground">{{ t('word-clientid') }}</div>
                  <div class="truncate text-foreground">{{ row.Client?.Id }}-{{ row.Client?.Remark }}</div>
                </div>
                <div class="min-w-0">
                  <div class="text-[11px] text-muted-foreground">{{ t('word-location') }}</div>
                  <div class="truncate text-foreground">{{ row.Location || '/' }}</div>
                </div>
                <div class="min-w-0">
                  <div class="text-[11px] text-muted-foreground">{{ t('word-remark') }}</div>
                  <div class="truncate text-foreground">{{ row.Remark || '-' }}</div>
                </div>
              </div>

              <div class="flex flex-wrap items-center gap-1.5 border-t pt-2.5">
                <Button
                  v-if="!row.IsClose"
                  variant="outline"
                  size="icon-sm"
                  class="size-8 text-amber-600"
                  :title="t('confirm.stop')"
                  :aria-label="t('confirm.stop')"
                  @click="askAction('stop', row)"
                >
                  <Pause class="size-3.5" />
                </Button>
                <Button
                  v-else
                  variant="outline"
                  size="icon-sm"
                  class="size-8 text-blue-600"
                  :title="t('confirm.start')"
                  :aria-label="t('confirm.start')"
                  @click="askAction('start', row)"
                >
                  <Play class="size-3.5" />
                </Button>
                <RouterLink
                  :to="`/hosts/${row.Id}/edit`"
                  :class="buttonVariants({ variant: 'outline', size: 'icon-sm' })"
                  class="size-8 text-emerald-600"
                  :title="t('page-edit')"
                  :aria-label="t('page-edit')"
                >
                  <Pencil class="size-3.5" />
                </RouterLink>
                <Button
                  variant="outline"
                  size="icon-sm"
                  class="size-8 text-destructive"
                  :title="t('confirm.delete')"
                  :aria-label="t('confirm.delete')"
                  @click="askAction('delete', row)"
                >
                  <Trash2 class="size-3.5" />
                </Button>
                <Button
                  variant="ghost"
                  size="xs"
                  class="ml-auto h-8 gap-1 px-2 text-muted-foreground"
                  @click="toggleExpand"
                >
                  {{ expanded ? t('word-collapse') : t('word-detail') }}
                  <ChevronDown :class="cn('size-3.5 transition-transform', expanded && 'rotate-180')" />
                </Button>
              </div>
            </div>
          </template>

          <template #cell-ClientId="{ row }">
            {{ row.Client?.Id }}-{{ row.Client?.Remark }}
          </template>

          <template #cell-VerifyKey="{ row }">
            <span class="font-mono text-xs">{{ row.Client?.VerifyKey || '' }}</span>
          </template>

          <template #cell-Host="{ row }">
            <a
              :href="hostUrl(row)"
              target="_blank"
              rel="noopener noreferrer"
              class="font-medium text-blue-600 hover:underline"
            >{{ hostText(row) }}</a>
          </template>

          <template #cell-Scheme="{ row }">
            <div class="flex flex-wrap items-center gap-1">
              <Badge variant="secondary">{{ schemeLabel(row.Scheme) }}</Badge>
              <Badge v-if="row.AutoSSL" variant="info">{{ t('word-autosslbadge') }}</Badge>
            </div>
          </template>

          <template #cell-Target="{ row }">
            {{ row.Target?.TargetStr || '' }}
          </template>

          <template #cell-IsClose="{ row }">
            <Badge :variant="!row.IsClose ? 'success' : 'muted'">
              {{ !row.IsClose ? t('word-open') : t('word-close') }}
            </Badge>
          </template>

          <template #cell-IsConnect="{ row }">
            <a
              v-if="row.Client?.IsConnect"
              :href="hostUrl(row)"
              target="_blank"
              rel="noopener noreferrer"
              class="no-underline"
            >
              <Badge variant="success">{{ t('word-online') }}</Badge>
            </a>
            <Badge v-else variant="muted">{{ t('word-offline') }}</Badge>
          </template>

          <template #cell-option="{ row }">
            <div class="flex items-center justify-center gap-1">
              <Button
                v-if="!row.IsClose"
                variant="outline"
                size="icon-sm"
                class="size-7 text-amber-600 hover:bg-amber-50 hover:text-amber-700"
                :title="t('confirm.stop')"
                @click="askAction('stop', row)"
              >
                <Pause class="size-3.5" />
              </Button>
              <Button
                v-else
                variant="outline"
                size="icon-sm"
                class="size-7 text-blue-600 hover:bg-blue-50 hover:text-blue-700"
                :title="t('confirm.start')"
                @click="askAction('start', row)"
              >
                <Play class="size-3.5" />
              </Button>
              <Button
                variant="outline"
                size="icon-sm"
                class="size-7 text-destructive hover:bg-red-50 hover:text-destructive"
                :title="t('confirm.delete')"
                @click="askAction('delete', row)"
              >
                <Trash2 class="size-3.5" />
              </Button>
              <RouterLink
                :to="`/hosts/${row.Id}/edit`"
                :class="buttonVariants({ variant: 'outline', size: 'icon-sm' })"
                class="size-7 text-emerald-600 hover:bg-emerald-50 hover:text-emerald-700"
                :title="t('page-edit')"
              >
                <Pencil class="size-3.5" />
              </RouterLink>
            </div>
          </template>

          <template #expanded="{ row }">
            <HostCertificatePanel v-if="row.Scheme !== 'http'" :row="row" />
            <div class="detail-grid">
              <div class="detail-item">
                <b>{{ t('word-exportflow') }}</b>: {{ changeunit(row.Flow?.ExportFlow || 0) }}
              </div>
              <div class="detail-item">
                <b>{{ t('word-inletflow') }}</b>: {{ changeunit(row.Flow?.InletFlow || 0) }}
              </div>
              <div class="detail-item">
                <b>{{ t('word-crypt') }}</b>: {{ boolText(row.Client?.Cnf?.Crypt) }}
              </div>
              <div class="detail-item">
                <b>{{ t('word-compress') }}</b>: {{ boolText(row.Client?.Cnf?.Compress) }}
              </div>
              <div class="detail-item">
                <b>{{ t('word-basicusername') }}</b>: {{ row.Client?.Cnf?.U || '-' }}
              </div>
              <div class="detail-item">
                <b>{{ t('word-basicpassword') }}</b>: {{ row.Client?.Cnf?.P || '-' }}
              </div>
              <div class="detail-item">
                <b>PROXY Protocol</b>: {{ row.ProtoVersion || t('info-proxyprotocol-off') }}
              </div>
              <div class="detail-item">
                <b>{{ t('word-requestheader') }}</b>: {{ row.HeaderChange || '-' }}
              </div>
              <div class="detail-item">
                <b>{{ t('word-requesthost') }}</b>: {{ row.HostChange || '-' }}
              </div>
            </div>
          </template>
        </DataTable>
      </CardContent>
    </Card>

    <ConfirmDialog
      v-model:open="confirm.open"
      :title="confirm.title"
      :description="confirm.description"
      :confirm-text="confirm.confirmText"
      :destructive="confirm.destructive"
      :loading="confirm.loading"
      @confirm="runConfirm"
      @cancel="confirm.open = false"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { toast } from 'vue-sonner'
import { ChevronDown, Pause, Pencil, Play, Plus, Trash2 } from 'lucide-vue-next'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button, buttonVariants } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/controls'
import DataTable from '@/components/DataTable.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import HostCertificatePanel from '@/components/HostCertificatePanel.vue'
import { boot } from '@/lib/bootstrap'
import { fetchHosts, post } from '@/lib/api'
import { changeunit } from '@/lib/format'
import { confirmText, langreply, t } from '@/lib/i18n'
import { cn } from '@/lib/utils'

const PAGE_SIZES = [20, 50, 100, 200]
const STORAGE_KEY = 'nps_page_size'

const route = useRoute()
const rows = ref([])
const total = ref(0)
const loading = ref(false)
const page = ref(1)
const pageSize = ref(readPageSize())
const search = ref('')
const sortBy = ref('')
const sortOrder = ref('')
const selectedIds = ref([])
const expandedIds = ref([])
const pageSizes = PAGE_SIZES

const clientId = computed(() => {
  const value = Number(route.query.client_id || 0)
  return Number.isFinite(value) ? value : 0
})

const addLink = computed(() => ({
  path: '/hosts/add',
  query: clientId.value ? { client_id: String(clientId.value) } : {},
}))

const columns = computed(() => [
  { key: 'Id', label: t('word-id'), sortable: true },
  { key: 'ClientId', label: t('word-clientid'), sortable: true },
  { key: 'Remark', label: t('word-remark'), sortable: true },
  { key: 'VerifyKey', label: t('word-verifykey'), sortable: true },
  { key: 'Host', label: t('word-host'), sortable: true },
  { key: 'Scheme', label: t('word-scheme'), sortable: true },
  { key: 'Target', label: t('word-target'), sortable: true },
  { key: 'Location', label: t('word-location'), sortable: true },
  { key: 'IsClose', label: t('word-status'), sortable: true, class: 'text-center' },
  { key: 'IsConnect', label: t('word-clientstatus'), sortable: true, class: 'text-center' },
  { key: 'option', label: t('word-option'), class: 'text-center' },
])

const confirm = reactive({
  open: false,
  title: '',
  description: '',
  confirmText: '',
  destructive: false,
  loading: false,
  action: '',
  row: null,
  batch: false,
})

function readPageSize() {
  try {
    const saved = parseInt(window.localStorage.getItem(STORAGE_KEY) || '', 10)
    return PAGE_SIZES.includes(saved) ? saved : PAGE_SIZES[0]
  } catch (e) {
    return PAGE_SIZES[0]
  }
}

function savePageSize(size) {
  try {
    window.localStorage.setItem(STORAGE_KEY, String(size))
  } catch (e) {
    // ignore
  }
}

function schemeLabel(scheme) {
  const key = `word-${String(scheme || '').toLowerCase()}`
  const label = t(key)
  return label === key ? scheme : label
}

function boolText(value) {
  return value ? t('word-true') : t('word-false')
}

function isHttpsHost(row) {
  return Boolean(row.AutoSSL) || row.Scheme === 'https'
}

function hostPort(row) {
  if (row.AutoSSL) return ''
  return (isHttpsHost(row) ? boot.httpsProxyPort : boot.httpProxyPort) || ''
}

function hostText(row) {
  return `${row.Host || ''}${hostPort(row)}`
}

function hostUrl(row) {
  const scheme = isHttpsHost(row) ? 'https://' : 'http://'
  return `${scheme}${hostText(row)}${row.Location || ''}`
}

async function load() {
  loading.value = true
  try {
    const res = await fetchHosts(
      {
        offset: (page.value - 1) * pageSize.value,
        limit: pageSize.value,
        search: search.value,
        sort: sortBy.value,
        order: sortOrder.value,
        omit_certificates: 1,
        client_id: clientId.value,
      },
      clientId.value
    )
    rows.value = Array.isArray(res.rows) ? res.rows : []
    total.value = Number(res.total) || 0
    const visible = new Set(rows.value.map((row) => row.Id))
    selectedIds.value = selectedIds.value.filter((id) => visible.has(id))
    expandedIds.value = expandedIds.value.filter((id) => visible.has(id))
  } catch (e) {
    toast.error(langreply(e.message || 'load failed'))
  } finally {
    loading.value = false
  }
}

function onPageChange(value) {
  page.value = value
  load()
}

function onPageSizeChange(value) {
  pageSize.value = value
  page.value = 1
  savePageSize(value)
  load()
}

function onSearch(value) {
  search.value = value
  page.value = 1
  load()
}

function onSort({ field, order }) {
  sortBy.value = field
  sortOrder.value = order
  page.value = 1
  load()
}

function askAction(action, row) {
  confirm.open = true
  confirm.action = action
  confirm.row = row
  confirm.batch = false
  confirm.destructive = action === 'delete'
  confirm.loading = false
  confirm.title = confirmText(action)
  confirm.description = `ID: ${row.Id}${row.Host ? ` · ${row.Host}` : ''}`
  confirm.confirmText = action === 'delete' ? t('word-delete') : t('word-confirm')
}

function askBatchDelete() {
  if (!selectedIds.value.length) {
    toast.warning(confirmText('noselected'))
    return
  }
  confirm.open = true
  confirm.action = 'delete'
  confirm.row = null
  confirm.batch = true
  confirm.destructive = true
  confirm.loading = false
  confirm.title = confirmText('delete')
  confirm.description = `${selectedIds.value.length} ${t('word-items')}`
  confirm.confirmText = t('word-delete')
}

const endpoints = {
  start: '/index/hoststart',
  stop: '/index/hoststop',
  delete: '/index/delhost',
}

async function runConfirm() {
  if (confirm.loading) return
  confirm.loading = true
  try {
    if (confirm.batch) {
      const ids = [...selectedIds.value]
      for (const id of ids) {
        await post('/index/delhost', { id })
      }
      selectedIds.value = []
      confirm.open = false
      toast.success(t('confirm.delete'))
      await load()
    } else {
      const res = await post(endpoints[confirm.action], { id: confirm.row.Id })
      if (res.status === 1) {
        toast.success(langreply(res.msg))
        confirm.open = false
        await load()
      } else {
        toast.error(langreply(res.msg))
      }
    }
  } catch (e) {
    toast.error(langreply(e.message || 'operation failed'))
  } finally {
    confirm.loading = false
  }
}

watch(
  () => route.query.client_id,
  () => {
    page.value = 1
    search.value = ''
    sortBy.value = ''
    sortOrder.value = ''
    selectedIds.value = []
    expandedIds.value = []
    load()
  }
)

onMounted(load)
</script>
