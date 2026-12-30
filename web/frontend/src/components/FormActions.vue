<template>
  <div
    class="sticky sticky-above-mobile-nav z-20 -mx-3 flex items-center gap-2 border-t bg-background/95 px-3 py-2.5 backdrop-blur supports-[backdrop-filter]:bg-background/85 sm:static sm:mx-0 sm:justify-end sm:border-0 sm:bg-transparent sm:p-0 sm:pb-1 sm:backdrop-blur-none"
  >
    <RouterLink
      :to="cancelTo"
      :class="buttonVariants({ variant: 'outline', size: 'sm' })"
      class="h-10 min-w-16 flex-1 sm:h-8 sm:flex-none"
    >
      {{ t('word-cancel') }}
    </RouterLink>
    <Button type="submit" size="sm" :disabled="loading" class="h-10 min-w-24 flex-1 sm:h-8 sm:flex-none">
      <Loader2 v-if="loading" class="size-3.5 animate-spin" />
      <component :is="icon" v-else-if="icon" class="size-3.5" />
      {{ submitText }}
    </Button>
  </div>
</template>

<script setup>
import { Loader2 } from 'lucide-vue-next'
import { Button, buttonVariants } from '@/components/ui/button'
import { t } from '@/lib/i18n'

defineProps({
  cancelTo: { type: [String, Object], required: true },
  submitText: { type: String, default: '' },
  loading: { type: Boolean, default: false },
  icon: { type: [Object, Function], default: null },
})
</script>
