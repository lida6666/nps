<template>
  <Card class="gap-0 overflow-hidden py-0">
    <CardHeader class="border-b px-3.5 py-2.5 sm:px-4">
      <CardTitle class="flex items-center gap-1.5 text-[13px] font-semibold">
        <component :is="icon" v-if="icon" class="size-3.5 text-muted-foreground" />
        <span>{{ title }}</span>
      </CardTitle>
      <p v-if="description" class="text-[11px] text-muted-foreground">{{ description }}</p>
    </CardHeader>
    <CardContent class="p-3.5 sm:p-4">
      <slot />
    </CardContent>
  </Card>
</template>

<script setup>
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'

defineProps({
  title: { type: String, default: '' },
  description: { type: String, default: '' },
  icon: { type: [Object, Function], default: null },
})
</script>
