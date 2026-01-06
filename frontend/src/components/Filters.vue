<script setup lang="ts">
import { computed, effect, ref, useTemplateRef } from 'vue';
import { vOnClickOutside } from "@vueuse/components"

import { useFiltersStore } from '../filters';
import CheckIcon from '../icons/CheckIcon.vue';
import { onClickOutside, useTemplateRefsList } from '@vueuse/core';

defineProps<{ isOpened: boolean }>()
const emit = defineEmits<{ close: [] }>()

const filters = useFiltersStore()

const isSortOpened = ref(false)

const sorters = [
  ["Ticker A-Z", "ticker", false],
  ["Ticker Z-A", "ticker", true],
  null,
  ["Price highest first", "target_to", true],
  ["Price lowest first", "target_to", false],
  null,
  ["Most recent first", "time", false],
  ["Most recent last", "time", true],
  null,
  ["Change most positive", "change", true],
  ["Change most negative", "change", false],
]

const selectedSort = computed(() => {
  const sorter = sorters.find((sorter) => {
    if (sorter == null) return false

    const [_, sort, order] = sorter;

    return sort == filters.sort && order == filters.order
  })

  return sorter?.[0] ?? "unknown"
});

const containerRef = useTemplateRef("container")
onClickOutside(containerRef, () => {
  if (!isSortOpened.value) {
    emit("close")
  }
});

const PRICE = 0;
const CHANGE = 1;

type Ranges = typeof PRICE | typeof CHANGE;

function handleRangeChange(kind: Ranges, isMax: boolean, ev: globalThis.KeyboardEvent & { currentTarget: HTMLInputElement }) {
  const value = ev.currentTarget.valueAsNumber;

  if (kind == PRICE && isMax) filters.targetMax = value;
  else if (kind == PRICE && !isMax) filters.targetMin = value;
  else if (kind == CHANGE && isMax) filters.changeMax = value;
  else if (kind == CHANGE && !isMax) filters.changeMin = value;

  filters.nextVersion()
}

</script>

<template>

  <div ref="container" class="
      glass-bar fixed transition-all ease-out-back duration-400 p-4 z-50
      right-[min(3.75rem,calc((100vw-320px)/2))]
      md:left-[min(3.75rem,calc((100vw-320px)/2))]
      w-[50vw] min-w-[320px] max-w-[320px]
      flex flex-col gap-4
    "
    :class="{ 'bottom-15 md:bottom-auto md:top-0 scale-y-90 pointer-events-none opacity-0': !isOpened, 'bottom-20 md:bottom-auto md:top-5': isOpened }"
    :aria-hidden="!isOpened"
  >

    <div role="select" class="px-4 py-2 flex items-center gap-2 h-7 relative">
      <span class="mr-auto text-lg md:text-base">Sort by</span>
      <span role="button" tabindex="0" class="
          bg-stone-600/75 px-2 py-1 text-sm md:text-xs font-bold rounded-full cursor-pointer
          hover:bg-stone-400/55
        " @click="isSortOpened = !isSortOpened">{{ selectedSort }}</span>

      <div class="absolute glass-bar bg-stone-800/80 flex flex-col py-2 rounded-xl right-1 transition-all z-51"
        :class="{ '-bottom-12 md:bottom-auto md:-top-2': isSortOpened, '-bottom-15 md:bottom-auto md:-top-5 opacity-0 pointer-events-none': !isSortOpened }"
        :aria-hidden="!isSortOpened" :aria-expanded="isSortOpened"
        v-on-click-outside="() => isSortOpened && (isSortOpened = false)">
        <template v-for="sorter in sorters">
          <span class="flex gap-2 px-2 hover:bg-stone-200/10 cursor-pointer" v-if="sorter != null" @click="() => {
            filters.sort = sorter[1];
            filters.order = sorter[2];
            filters.nextVersion();
            filters.clearSearch();
            isSortOpened = false;
          }">
            <CheckIcon size="20px" :class="{ 'opacity-0': filters.sort != sorter[1] || filters.order != sorter[2] }" />
            {{ sorter[0] }}
          </span>
          <div v-else class="h-px w-full my-1 bg-stone-600" />
        </template>
      </div>
    </div>

    <div class="px-4 py-2 flex items-center gap-2 h-7 relative">
      <span class="mr-auto text-lg md:text-base">Price</span>

      <input type="number" placeholder="Min" class="number-input" @input="ev => handleRangeChange(PRICE, false, ev)" />
      <input type="number" placeholder="Max" class="number-input" @input="ev => handleRangeChange(PRICE, true, ev)" />
    </div>

    <div class="px-4 py-2 flex items-center gap-2 h-7 relative">
      <span class="mr-auto text-lg md:text-base">Change</span>

      <input type="number" placeholder="Min" class="number-input" @input="ev => handleRangeChange(CHANGE, false, ev)" />
      <input type="number" placeholder="Max" class="number-input" @input="ev => handleRangeChange(CHANGE, true, ev)" />
    </div>
  </div>
</template>

<style scoped>
@reference "../styles/style.css";

.number-input {
  @apply px-2 bg-stone-600/75 rounded-md w-[8ch];
}

.number-input::-webkit-inner-spin-button {
  display: none;
}
</style>
