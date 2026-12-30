<template>
  <div ref="el" :style="{ height: `${effectiveHeight}px`, width: '100%' }" />
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as echarts from 'echarts/core'
import { LineChart, PieChart } from 'echarts/charts'
import {
  GridComponent,
  LegendComponent,
  TooltipComponent,
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'

echarts.use([LineChart, PieChart, GridComponent, LegendComponent, TooltipComponent, CanvasRenderer])

const props = defineProps({
  option: { type: Object, required: true },
  height: { type: Number, default: 280 },
  mobileHeight: { type: Number, default: 0 },
})

const el = ref(null)
const isMobile = ref(typeof window !== 'undefined' ? window.matchMedia('(max-width: 639px)').matches : false)
let mobileQuery = null
let chart = null
let resizeObserver = null

const effectiveHeight = computed(() => {
  if (!isMobile.value) return props.height
  return props.mobileHeight > 0 ? props.mobileHeight : Math.min(props.height, 220)
})

function onMediaChange(event) {
  isMobile.value = event.matches
  if (chart) setTimeout(() => chart && chart.resize(), 0)
}

function render() {
  if (!chart) return
  chart.setOption(props.option, true)
}

onMounted(() => {
  if (typeof window !== 'undefined' && window.matchMedia) {
    mobileQuery = window.matchMedia('(max-width: 639px)')
    isMobile.value = mobileQuery.matches
    if (mobileQuery.addEventListener) mobileQuery.addEventListener('change', onMediaChange)
    else mobileQuery.addListener?.(onMediaChange)
  }
  chart = echarts.init(el.value)
  render()
  if (typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => chart && chart.resize())
    resizeObserver.observe(el.value)
  }
  window.addEventListener('resize', handleResize)
})

function handleResize() {
  if (chart) chart.resize()
}

watch(() => props.option, render, { deep: true })

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  if (mobileQuery) {
    if (mobileQuery.removeEventListener) mobileQuery.removeEventListener('change', onMediaChange)
    else mobileQuery.removeListener?.(onMediaChange)
  }
  if (resizeObserver) resizeObserver.disconnect()
  if (chart) {
    chart.dispose()
    chart = null
  }
})
</script>
