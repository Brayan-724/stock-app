<script setup lang="ts">
import { computed } from 'vue';
import type { StockTicker } from '../ticker';

const props = defineProps<StockTicker & { sidebarVariant?: boolean }>()

const target_diff = computed(() => (props.target_to / props.target_from - 1) * 100);

const risingColor = computed(() => ({
  "bg-white text-black": target_diff.value == 0,
  "bg-red-600": target_diff.value < 0,
  "bg-red-700": target_diff.value > -7 && target_diff.value < 0,
  "bg-green-600": target_diff.value > 0,
  "bg-green-700": target_diff.value < 7 && target_diff.value > 0,

  'text-3xl md:text-2xl': props.sidebarVariant,
  'text-2xl md:text-xl': !props.sidebarVariant
}))

</script>

<template>
  <article :aria-label="props.company" class="grid grid-cols-[1fr_auto] justify-between md:px-4 py-3" tabindex="0"
    :class="{ 'border border-stone-500 rounded-md p-1 px-2': !sidebarVariant }">
    <span aria-label="Ticker symbol" class="font-bold"
      :class="{ 'text-3xl md:text-2xl': sidebarVariant, 'text-2xl md:text-xl': !sidebarVariant }">
      {{ props.ticker }}
    </span>

    <span aria-label="Current target" class="text-2xl md:text-xl font-semibold justify-self-end">
      ${{ props.target_to.toFixed(2) }}
    </span>

    <span aria-label="Company name"
      class="overflow-hidden text-ellipsis text-nowrap text-sm md:text-xs font-medium text-stone-400"
      :class="{ 'text-3xl md:text-2xl': sidebarVariant, 'text-2xl md:text-xl': !sidebarVariant }">
      {{ props.company }}
    </span>

    <span aria-label="Target variance"
      class="flex justify-end font-bold text-sm md:text:xs p-1 min-w-[8ch] rounded justify-self-end"
      :class="risingColor">
      {{ target_diff == 0 ? "" : target_diff > 0 ? "+" : "-" }}{{ Math.abs(target_diff).toFixed(2) }}%
    </span>
  </article>
</template>
