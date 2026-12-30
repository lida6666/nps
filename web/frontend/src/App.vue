<template>
  <RouterView />
  <Toaster
    :position="isMobile ? 'top-center' : 'top-right'"
    :offset="isMobile ? { top: '68px' } : undefined"
    :mobile-offset="{ top: '68px' }"
    rich-colors
    close-button
  />
</template>

<script setup>
import { onBeforeUnmount, onMounted, ref, watchEffect } from 'vue'
import { useRoute } from 'vue-router'
import { Toaster } from 'vue-sonner'
import { language, t } from '@/lib/i18n'

const route = useRoute()
const isMobile = ref(typeof window !== 'undefined' ? window.matchMedia('(max-width: 639px)').matches : false)
let mobileQuery = null

function onMediaChange(event) {
  isMobile.value = event.matches
}

onMounted(() => {
  if (typeof window !== 'undefined' && window.matchMedia) {
    mobileQuery = window.matchMedia('(max-width: 639px)')
    isMobile.value = mobileQuery.matches
    if (mobileQuery.addEventListener) mobileQuery.addEventListener('change', onMediaChange)
    else mobileQuery.addListener?.(onMediaChange)
  }
})

onBeforeUnmount(() => {
  if (mobileQuery) {
    if (mobileQuery.removeEventListener) mobileQuery.removeEventListener('change', onMediaChange)
    else mobileQuery.removeListener?.(onMediaChange)
  }
})

watchEffect(() => {
  const key = route.meta.titleKey || (route.path === '/login' ? 'title-login' : route.path === '/register' ? 'title-register' : 'title-admin')
  document.title = t(key)
  document.documentElement.lang = language.value
})
</script>
