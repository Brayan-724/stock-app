<script setup lang="ts">
import { computed } from 'vue';
import type { StockTicker } from '../ticker';

const props = defineProps<StockTicker>()

const target_diff = computed(() => (props.target_to / props.target_from - 1) * 100);

const isRising = computed(() => target_diff.value > 0);

const risingColor = computed(() => ({
  "bg-red-600": target_diff.value < 0,
  "bg-red-700": target_diff.value > -7 && target_diff.value < 0,
  "bg-green-600": target_diff.value > 0,
  "bg-green-700": target_diff.value < 7 && target_diff.value > 0,
}))

</script>

<template>
  <div class="flex justify-between h-16">
    <div class="flex flex-col justify-between">
      <div class="text-3xl font-bold">
        {{ props.ticker }}
      </div>
      <div class="text-sm font-medium text-stone-400">
        {{ props.company }}
      </div>
    </div>

    <div class="flex flex-col justify-between items-end">
      <span class="text-2xl font-semibold">
        ${{ props.target_to.toFixed(2) }}
      </span>
      <span class="flex justify-end font-bold text-sm p-1 min-w-[8ch] rounded" :class="risingColor">
        {{ isRising ? "+" : "-" }}{{ Math.abs(target_diff).toFixed(2) }}%
      </span>
    </div>
  </div>
</template>
