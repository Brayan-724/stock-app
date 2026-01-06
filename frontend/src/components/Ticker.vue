<script setup lang="ts">
import { computed } from 'vue';
import type { StockTicker } from '../ticker';

const props = defineProps<StockTicker>()

const target_diff = computed(() => (props.target_to / props.target_from - 1) * 100);

const risingColor = computed(() => ({
  "bg-white text-black": target_diff.value == 0,
  "bg-red-600": target_diff.value < 0,
  "bg-red-700": target_diff.value > -7 && target_diff.value < 0,
  "bg-green-600": target_diff.value > 0,
  "bg-green-700": target_diff.value < 7 && target_diff.value > 0,
}))

</script>

<template>
  <article :aria-label="props.company" class="flex justify-between h-16 md:h-13 md:px-4" tabindex="0">
    <div class="flex flex-col justify-between">
      <span aria-label="Ticker symbol" class="text-3xl md:text-2xl font-bold">
        {{ props.ticker }}
      </span>
      <span aria-label="Company name" class="max-w-[164px] overflow-hidden text-ellipsis text-nowrap text-sm md:text-xs font-medium text-stone-400">
        {{ props.company }}
      </span>
    </div>

    <div class="flex flex-col justify-between items-end">
      <span aria-label="Current target" class="text-2xl md:text-xl font-semibold">
        ${{ props.target_to.toFixed(2) }}
      </span>
      <span aria-label="Target variance" class="flex justify-end font-bold text-sm md:text:xs p-1 min-w-[8ch] rounded"
        :class="risingColor">
        {{ target_diff == 0 ? "" : target_diff > 0 ? "+" : "-" }}{{ Math.abs(target_diff).toFixed(2) }}%
      </span>
    </div>
  </article>
</template>
