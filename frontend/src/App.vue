<script setup lang="ts">
import { vElementBounding } from '@vueuse/components'
import { useWindowScroll, useWindowSize } from '@vueuse/core'
import { type Ref } from 'vue';
import TickerList from './components/TickerList.vue';
import Toolbar from './components/Toolbar.vue';
import { useFiltersStore } from './filters';
import { usePagination } from './pagination';

const filters = useFiltersStore()

const { height: winHeight } = useWindowSize()
const { y: yScroll } = useWindowScroll()

const pagination = usePagination()


filters.$subscribe(() => {
  pagination.$reset()
  yScroll.value = 0
})
</script>

<template>

  <div class="md:flex flex-row-reverse min-h-dvh">
    <div class="flex-1 md:sticky top-0 h-fit max-h-dvh md:p-2">
      <RouterView />
    </div>

    <div class="md:border border-transparent border-r-stone-700 md:py-5">
      <Toolbar />

      <h2 class="text-lg px-4 md:hidden"> Stocks </h2>

      <ul role="feed" aria-label="List of tickers" class="p-4 md:px-0 md:pt-0 md:w-xs" v-element-bounding="({ y, height }: { y: Ref<number>, height: Ref<number> }) => {
        y.value + height.value < winHeight + 500 ? pagination.nextPage() : null
      }">

        <TickerList v-for="pageOffset in pagination.pages" :key="filters.key(pageOffset)" :offset="pageOffset"
          :provideUrl="() => filters.listURL" :pageSize="filters.limit" @loaded="pagination.loaded"
          @reachedEnd="pagination.reachedEnd" />

      </ul>
    </div>
  </div>
</template>
