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


</script>

<template>

  <div class="glass-bar fixed transition-all ease-out-back duration-400 w-[65vw] right-15 p-4 z-50" ref="container"
    :class="{ 'bottom-15 scale-y-90 pointer-events-none opacity-0': !isOpened, 'bottom-20': isOpened }">

    <div role="select" class="px-4 py-2 flex items-center gap-2 h-7 relative">
      <span id="labeler" class="mr-auto text-lg">Sort by</span>
      <span aria-labelledby="labeler" role="button" class="
          bg-stone-200/45 px-2 py-1 text-sm font-bold rounded-full cursor-pointer
          hover:bg-stone-200/55
        " @click="isSortOpened = !isSortOpened">{{ selectedSort }}</span>

      <div class="absolute glass-bar bg-stone-800/80 flex flex-col py-2 rounded-xl right-1 transition-all"
        :class="{ '-bottom-12': isSortOpened, '-bottom-15 opacity-0 pointer-events-none': !isSortOpened }"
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

  </div>


</template>
